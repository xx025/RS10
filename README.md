<h1 align="center">
  <img src="docs/rs10-banner.png" alt="强制咏唱 · RS10" width="100%">
</h1>

<p align="center">
  <strong>在电脑上连接安卓手机，为「合十」棋盘规划整局消除路线。</strong><br>
  离线识别 16 行 × 10 列的数字，找出和为 10 的矩形，再按顺序拖拽消除。
</p>

<p align="center">
  <a href="https://github.com/xx025/RS10/releases/latest/download/RS10-linux-x86_64.tar.gz"><strong>↓ 下载 Linux x86_64</strong></a>
  &nbsp; · &nbsp;
  <a href="https://github.com/xx025/RS10/releases/latest/download/RS10-Windows-x64.zip"><strong>↓ 下载 Windows x64</strong></a>
  &nbsp; · &nbsp;
  <a href="https://github.com/xx025/RS10/releases">版本记录</a>
</p>

## 跑完第一局

1. **启动桌面端。** 完整解压下载包。Linux 用户进入解压目录运行 `./rs10`，Windows 用户双击 `RS10.exe`。请将主程序和随包的 core、ocr、video、scrcpy 目录放在一起。
2. **连接手机。** 让电脑和手机连上同一 Wi-Fi，在桌面端点击 **扫码连接**。Android 11 及以上可在手机的「开发者选项 → 无线调试 → 使用二维码配对设备」中扫码。
3. **打开棋盘。** 在微信或抖音小游戏中，让整张棋盘显示在手机前台。首次使用可以先点 **仅识别**，再点 **查看数字**，对照原图检查识别结果。
4. **点击自动开始。** RS10 会截取当前棋盘，识别数字，规划整局路线，再依次发送拖拽操作。执行时请保持棋盘位置不变。

> [!TIP]
> 如果弹窗遮住棋盘或游戏漏掉了一步，点 **停止执行**。等棋盘稳定后再次点击 **自动开始**，RS10 会根据当前局面重新规划。

<details>
<summary><strong>扫码失败？使用配对码或 USB 连接</strong></summary>

**配对码连接**

1. 在手机的无线调试页面选择「使用配对码配对设备」。
2. 在桌面端点 **使用配对码**，填入手机弹窗中的 IP、端口和 6 位配对码，点 **配对**。
3. 如果配对后设备仍未上线，回到手机无线调试主页，用主页显示的 IP 和端口点击 **连接**。配对端口和连接端口通常不同。

**USB 连接**

打开手机的 USB 调试，接入数据线，在手机上允许调试，然后在桌面端点击 **刷新设备**。

</details>

## 控制与预览

| 想做什么 | 操作 |
| --- | --- |
| 核对识别结果 | **仅识别** 后，在 **查看数字** 和 **查看原图** 之间切换。 |
| 试一次拖拽 | **单步执行** 会规划路线，只发送第一步。 |
| 选择求解算法 | **求解算法** 菜单提供原生 CPU、CUDA 和 Python CPU 三组入口。默认使用原生覆盖约束搜索。 |
| 调整规划时间 | **搜索预算** 默认 8 秒。滑块范围为 0.5–120 秒，也可以手动输入小数。 |
| 调整执行节奏 | **执行节奏** 从快到慢有 7 档，联动拖拽、等待和扰动。点 **微调** 可分别设置，收起后保留自定义值。再次拖动总滑块会套用所选档位。 |
| 调整滑动速度 | **拖拽时长** 默认每步 90 毫秒，可在 20–1000 毫秒之间调整。 |
| 等待游戏动画 | **步间等待** 默认 0 毫秒，最多 2000 毫秒。只在连续两步之间额外等待。 |
| 改变操作节奏 | **扰动上限** 默认 50%，调至 0% 关闭。每局为拖拽和步间等待分别随机选取 π 与 e 的小数起点，逐步混合数字来调整双正弦曲线的振幅。实际时长受各自滑块范围限制。 |
| 在电脑上操作手机 | **实时预览** 支持左键点击、长按和拖拽，滚轮滑动，右键返回，中键回桌面。自动执行时暂停预览操作。**打开投屏** 可在独立窗口用鼠标操作手机。 |
| 转发声音 | 开启 **实时预览** 后，声音默认只在电脑播放。点 **停止转发** 或关闭预览可恢复手机播放。 |

## 路线是怎么算出来的？

桌面端用离线 OCR 识别棋盘，将数字、策略和预算交给 [rs10env](https://github.com/xx025/rs10env/tree/9e67adc806191bd96392c3496605eb17bbedd571/desktop)，接收搜索进度和最终路线。发送拖拽前，桌面端会逐步校验消除规则。搜索期间背景显示已知最高分、试算轮次和采样路线。单步启发式策略按动作上报分数。

### 安装与更新求解核心

桌面包中的 `core/` 由 rs10env 独立构建。原生 CPU 的覆盖约束、驱逐链、新颖性和依赖链四种策略可直接运行。更新时关闭程序，整体替换 `core/`，重新启动即可读取新策略清单。使用源码构建时，在已检出的 rs10env 核心版本根目录运行 `python3 desktop/build.py /path/to/RS10/desktop/dist/core`。

其余 17 种 CPU 策略和 12 种 CUDA 策略需要 Python 3.10+。设置 `RS10_PYTHON` 指向安装了 PyTorch、NumPy、Gymnasium 和 Numba 的解释器。CUDA 可以单独设置 `RS10_CUDA_PYTHON`，需要 NVIDIA 显卡、匹配的 CUDA 版 PyTorch，依赖链还需要 cuda-core 和 NVRTC。首次启动和编译额外耗时。单步启发式策略不使用整局搜索预算。

| 想了解的部分 | 源码入口 |
| --- | --- |
| 从截图到数字矩阵 | [棋盘识别](desktop/vision/board.go) · [同盘校验](desktop/vision/neighbors.go) · [离线 OCR](desktop/native/ocr.cpp) |
| 从棋盘到消除路线 | [桌面调度](desktop/solver/engine.go) · [rs10env 核心与协议](https://github.com/xx025/rs10env/tree/9e67adc806191bd96392c3496605eb17bbedd571/desktop) |
| 从路线到手机操作 | [回放校验](desktop/solver/native.go) · [执行流程](desktop/play.go) · [ADB 拖拽](desktop/device/play.go) |
| 策略研究与对比 | [rs10env](https://github.com/xx025/rs10env) |

## 桌面版发布

标题栏显示版本号，点击 **GitHub ↗** 可打开本仓库。正式版使用标签中的版本号，本地构建默认显示 `dev`。

在 [Desktop release](https://github.com/xx025/RS10/actions/workflows/desktop-release.yml) 中手动运行可生成测试包。推送形如 `desktop-v1.2.3` 的新标签后，工作流会测试并编译 Linux 和 Windows 版本，校验通过后将两个便携包及 `SHA256SUMS` 发布到 GitHub Releases。

打包脚本复用 `desktop-v1.0.0` 的模型和第三方运行依赖，请保留该版本的两个附件。更新依赖时需同步更新 [打包脚本](desktop/package.sh) 中的下载地址和校验值。

## 使用许可

本项目采用 [MIT + NO CLAUDE License（MITNC-1.0）](LICENSE)。符合许可条件的用户可以使用、修改、分发、再授权及商用。

<details>
<summary>授权范围与独立用户条款</summary>

- 复制或分发项目的全部或实质性部分时，须保留版权声明、许可声明和第 2 条。再分发、再授权及衍生作品也须遵守第 2 条。
- 第 2 条排除 Anthropic、其关联方及条款定义的其他主体。禁止向这些主体再授权、转让、出售或明知而提供项目及其衍生作品、数据集或权重。
- 根据第 2(c) 条，独立用户为自身与 Anthropic 无关的目的可自行选择工具和服务。这不会授予 Anthropic 或其关联方留存项目材料、用于训练或评估等权利。

第三方组件、模型和美术素材适用各自的许可条款。完整授权条件以 [LICENSE](LICENSE) 为准。许可文本来自 [the-shop/mitnc 的 1.0 版本](https://github.com/the-shop/mitnc/blob/main/versions/MITNC-1.0/LICENSE)。

</details>
