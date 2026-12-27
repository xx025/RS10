#!/usr/bin/env bash
# Run from desktop/ on Linux x86_64 with Go, GCC and MinGW installed.
set -euo pipefail
version=${VERSION:-dev}
[[ "$version" =~ ^(dev(-[0-9a-f]+)?|v[0-9]+\.[0-9]+\.[0-9]+)$ ]]
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
linux="$work/RS10-linux-x86_64"
windows="$work/RS10-Windows-x64"
ort="$work/onnxruntime-linux-x64-1.23.2"
out="$PWD/release"
mkdir -p "$out"

# Reuse only the pinned third-party tools and models. Build all RS10 binaries below.
base=https://github.com/xx025/RS10/releases/download/desktop-v1.0.0
fetch() {
    local url=$1 name=$2 digest=$3
    curl --fail --location --silent --show-error --retry 3 "$url" -o "$work/$name"
    echo "$digest  $work/$name" | sha256sum -c -
}
fetch "$base/RS10-linux-x86_64.tar.gz" linux.tar.gz a18dbe4dc2c7770453459bc5013aa2a0b71faf9f6dcca5dad642bf369836de47
fetch "$base/RS10-Windows-x64.zip" windows.zip b203a1c0c6e24a200593597454500b482692b748a08bb17cfe2a7caa1e8df795
fetch https://github.com/microsoft/onnxruntime/releases/download/v1.23.2/onnxruntime-linux-x64-1.23.2.tgz ort.tgz 1fa4dcaef22f6f7d5cd81b28c2800414350c10116f5fdd46a2160082551c5f9b
tar -xzf "$work/linux.tar.gz" -C "$work" --exclude='*/ocr/read' RS10-linux-x86_64/{ocr,scrcpy,video}
unzip -q "$work/windows.zip" '*/ocr/*' '*/scrcpy/*' '*/video/*' -x '*/ocr/read.exe' -d "$work"
tar -xzf "$work/ort.tgz" -C "$work"
cp ../LICENSE "$linux/"
cp ../LICENSE "$windows/"

flags="-s -w -X main.version=$version"
go build -trimpath -ldflags="$flags" -o "$linux/rs10" .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$flags -H=windowsgui" -o "$windows/RS10.exe" .
# Fetch only the reviewed rs10env revision. Build both cores from the same checkout.
core_rev=9e67adc806191bd96392c3496605eb17bbedd571
git init -q "$work/rs10env"
git -C "$work/rs10env" fetch -q --depth 1 https://github.com/xx025/rs10env.git "$core_rev"
git -C "$work/rs10env" checkout -q --detach "$core_rev"
python3 "$work/rs10env/desktop/build.py" "$linux/core"
g++ -std=c++17 -O3 -s -I "$ort/include" native/ocr.cpp -L "$linux/ocr" \
    -Wl,-rpath,'$ORIGIN' -l:libonnxruntime.so.1 -o "$linux/ocr/read"
wincc=(x86_64-w64-mingw32-g++-posix -std=c++17 -O3 -s -static -mwindows -Wl,--stack,33554432)
python3 "$work/rs10env/desktop/build.py" "$windows/core" --windows
"${wincc[@]}" -municode -D_stdcall=__stdcall -I "$ort/include" native/ocr.cpp \
    "$windows/ocr/onnxruntime.dll" -o "$windows/ocr/read.exe"

# One legal pair and one OCR tile exercise both native programs without a phone.
board=$(printf '19%0158d' 0)
[[ $("$linux/core/rs10-core" --seconds 0.05 <<< "$board") == '0 0 0 1' ]]
head -c 2304 /dev/zero | "$linux/ocr/read" "$linux/ocr/inference.onnx" | grep -E '^-?[0-9]+ '
for binary in "$linux/rs10" "$windows/RS10.exe"; do
    grep -aFq "$version" "$binary"
done
for binary in "$windows/RS10.exe" "$windows/core/rs10-core.exe" "$windows/ocr/read.exe"; do
    file "$binary" | grep 'PE32+'
done

cd "$work"
tar -czf "$out/RS10-linux-x86_64.tar.gz" RS10-linux-x86_64
python3 -m zipfile -c "$work/RS10-Windows-x64.zip" RS10-Windows-x64
mv "$work/RS10-Windows-x64.zip" "$out/"
cd "$out"
tar -tzf RS10-linux-x86_64.tar.gz >/dev/null
unzip -tq RS10-Windows-x64.zip
sha256sum RS10-linux-x86_64.tar.gz RS10-Windows-x64.zip > SHA256SUMS
