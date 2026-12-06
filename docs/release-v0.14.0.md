# v0.14.0 · 可选无 WebView 验证与六端接入

- 增加实验性的奇瑞腾讯位置挑战流程：HTTP 两图、图像定位、有限工作量计算、隔离 V8 动态参数、单次校验，无需启动浏览器。
- 六端增加私有 HTTPS `CaptchaSolver`、手机号绑定的一次性 `CaptchaTicket` 和单次短信衔接。服务不接收手机号或奇瑞登录态；票据在短信发送前消费，失败不重试。
- Python 提供可选 `[protocol]` 依赖和 macOS 本地隔离运行。其他五端通过显式配置的自托管服务接入，没有内置移动端 TDC 引擎。
- 提供 Docker Compose：Python 网络服务与禁网 Node worker 分离，Unix socket 通信，非 root、只读根目录及资源限制。默认只开放宿主本机端口，需自行接入 HTTPS。
- 保留 v0.13.0 人工滑块与轻量页面默认行为，QQ/智云/捷途验证路径不变。

接入、部署、错误与验收边界见 [browserless-captcha.md](browserless-captcha.md)。现有样本已完成无浏览器校验、短信发送并由用户确认收件；不承诺所有挑战都可求解。服务方动态 JS 每次获取，不随 SDK 分发，也不是完全独立重写的 TDC 算法。

本版通过六端离线回归、iOS 目标编译与移动端产物构建；Docker 部署烟测以本次 GitHub CI 结果为准。本地未启动 Docker daemon。完整真机移动端登录仍需宿主集成后验证。

仓库保持私有。以源码和 GitHub Release 附件分发，未发布到 PyPI、Maven Central、Packagist 或 OHPM；未部署到用户生产服务器。本次不加入新的蓝牙钥匙或 App 业务改动。
