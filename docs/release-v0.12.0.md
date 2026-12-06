# v0.12.0 · 六端滑块验证与短信登录衔接

- 六端增加手机号绑定的 SliderSession，支持官方页面描述、结果校验、取消、五分钟本地过期与一次消费。
- iOS 提供 UIKit / SwiftUI 页面，Android 提供来源限定的 WebView Dialog，HarmonyOS 提供 ArkUI / ArkWeb 页面。
- 验证完成后显式发送一条登录短信；消费发生在请求前，网络失败不自动重发。保留旧版 proof 参数兼容。
- 拒绝错误来源、无效上下文、非成功结果及 terror_ 降级票据；保留合法结果的未知 JSON 字段。
- 同步六端接入文档、共享测试向量与生成一致性检查。QQ 图片验证和智云设备短信验证继续使用各自流程。

验证：六端离线测试、Go race/vet、iOS 目标编译、Android AAR 和 HarmonyOS HAR 构建。真实滑块回调、短信发送和完整账号登录仍待用户手动实测，本版不承诺线上验证已通过。

Android 独立 AAR 使用方需同时集成 androidx.webkit:webkit:1.12.1 并启用 AndroidX。Apple Watch 不提供滑块页面，需由配对 iPhone 完成验证。

仓库保持私有。未包含新的蓝牙钥匙或 App 业务改动。以源码及 GitHub Release 附件分发，未发布到 PyPI、Maven Central、Packagist 或 OHPM。
