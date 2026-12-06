# v0.13.0 · 轻量滑块页面与六端会话绑定

- iOS、Android、鸿蒙默认加载 SDK 内置轻量 HTML，只动态加载腾讯官方验证码组件及其必要依赖，省去整套奇瑞 H5 的框架、统计及调试资源。
- 三个移动端保留显式官方 H5 兼容选项；模式切换需创建新 Session，不自动切换或重发短信。
- Python、Go、PHP、Swift、Kotlin、ArkTS 增加轻量页面准备 API，绑定 SDK 自有页面来源及每次随机 bridge_nonce。回调核对来源、会话、有效期，短信发送继续一次消费。
- 生成页面、静态资源及跨端测试向量保持一致，nonce 不进入短信业务参数；拒绝 terror_ 和 trerror_ 降级票据。
- 同步接入说明，增加页面回调、错误、取消、来源与随机标识测试。

验证：六端离线测试、iOS 目标编译、Android AAR、鸿蒙 HAR 构建通过。真实 macOS WebKit 从自定义 scheme 页面加载验证码和两图成功。此前轻量原型已经用户手动验证，SDK 短信接口返回 200，并由用户确认收件。

验收边界：短信实测来自 Mac 本机 HTTP 页面，三个移动设备的完整人工验证与登录仍待真机确认。本版保留腾讯官方动态组件，尚未实现纯协议自动生成验证数据；浏览器样本耗时不代表所有设备的性能。

Android 独立 AAR 需要同时集成 androidx.webkit:webkit:1.12.1。Apple Watch 不提供滑块页面，由配对 iPhone 完成验证。宿主显式调用短信接口，组件本身不会自动发短信。

仓库保持私有。以源码及 GitHub Release 附件分发，没有发布到 PyPI、Maven Central、Packagist 或 OHPM。本次未加入新的蓝牙钥匙或 App 业务改动。
