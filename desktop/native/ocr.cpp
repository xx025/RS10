#include <onnxruntime_cxx_api.h>
#include <algorithm>
#include <array>
#include <iostream>
#include <vector>
#ifdef _WIN32
#include <fcntl.h>
#include <filesystem>
#include <fstream>
#include <io.h>
#endif

// Each input is a 48 x 48 grayscale tile. The model's CTC alphabet
// starts with blank, 0, 1, ... 9. Reject non-numeric predictions.
#ifdef _WIN32
int wmain(int argc, wchar_t** argv) try {
    if (_setmode(_fileno(stdin), _O_BINARY) == -1) return 1;
#else
int main(int argc, char** argv) try {
#endif
    if (argc != 2) return 1;
    Ort::Env env(ORT_LOGGING_LEVEL_ERROR, "rs10");
    Ort::SessionOptions options;
    options.SetIntraOpNumThreads(2);
#ifdef _WIN32
    // Keep Unicode paths out of ONNX Runtime's narrow string conversion.
    std::ifstream model(std::filesystem::path(argv[1]), std::ios::binary | std::ios::ate);
    const std::streamoff size = model.tellg();
    if (size <= 0) return 1;
    std::vector<char> bytes(size);
    if (!model.seekg(0).read(bytes.data(), size)) return 1;
    Ort::Session session(env, bytes.data(), bytes.size(), options);
#else
    Ort::Session session(env, argv[1], options);
#endif
    Ort::AllocatorWithDefaultOptions allocator;
    auto in = session.GetInputNameAllocated(0, allocator);
    auto out = session.GetOutputNameAllocated(0, allocator);
    const char* input = in.get();
    const char* output = out.get();
    auto mem = Ort::MemoryInfo::CreateCpu(OrtArenaAllocator, OrtMemTypeDefault);
    constexpr int side = 48, width = 96, plane = side * width;
    std::array<unsigned char, side * side> tile;
    while (std::cin.peek() != EOF) {
        std::vector<float> data;
        int batch = 0;
        while (batch < 16 && std::cin.read(reinterpret_cast<char*>(tile.data()), tile.size())) {
            data.resize((batch+1)*3*plane, 0);
            for (int ch=0; ch<3; ++ch)
                for (int y=0; y<side; ++y)
                    for (int x=0; x<side; ++x)
                        data[(batch*3+ch)*plane+y*width+x] = tile[y*side+x]/127.5f-1;
            ++batch;
        }
        if (!batch) return 2;
        std::array<int64_t,4> shape{batch,3,side,width};
        auto tensor = Ort::Value::CreateTensor<float>(mem, data.data(), data.size(), shape.data(), shape.size());
        auto result = session.Run(Ort::RunOptions{nullptr}, &input, &tensor, 1, &output, 1);
        auto dims = result[0].GetTensorTypeAndShapeInfo().GetShape();
        if (dims.size()!=3 || dims[0]!=batch || dims[2]<11) return 3;
        const float* scores = result[0].GetTensorData<float>();
        for (int i=0; i<batch; ++i) {
            int count=0, prev=0, digit=-1;
            float confidence=0;
            for (int t=0; t<dims[1]; ++t, scores+=dims[2]) {
                int key = std::max_element(scores, scores+dims[2])-scores;
                if (key && key!=prev) {
                    ++count;
                    digit=key-1;
                    confidence=scores[key];
                }
                prev=key;
            }
            if (count!=1 || digit<1 || digit>9) digit=-1;
            std::cout << digit << ' ' << confidence << '\n';
        }
    }
    return 0;
} catch (const std::exception& e) {
    std::cerr << e.what() << '\n';
    return 1;
}
