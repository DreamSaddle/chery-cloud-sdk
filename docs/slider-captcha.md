# 滑块验证与短信衔接

v0.13.0 默认使用轻量封装，保留旧版官方 H5 兼容选项。适用于奇瑞汽车账号服务（车辆后端 NTSP / DTSP / STSP 共用此账号登录）。QQ 的图片验证码和智云的设备短信验证继续使用各自流程，不把它们当成同一种滑块。

## 使用顺序

1. 用户输入手机号，创建新的 `SliderSession`。
2. 展示 SDK 内置的轻量 HTML，动态加载腾讯官方验证码组件，让用户手动完成滑块。三个移动端的页面组件默认使用轻量模式；页面本身不请求登录短信。
3. 页面成功回调后，由用户这次“获取验证码”操作调用带 Session 的短信方法。SDK 将结果补齐上下文并发送一次。
4. 用户收到短信后，调用原来的验证码登录方法。

不需要先用空证明发短信“试探”是否需要滑块。每次重新请求短信创建新的 Session。页面回调成功仅表示本地结构校验通过，是否有效仍由奇瑞短信服务验证。

| 端 | 创建会话 | 完成滑块后的短信方法 | 页面 |
|---|---|---|---|
| Swift | `try SliderSession(phone: phone)` | `try await client.sendSMSCode(phone: phone, slider: session)` | UIKit `SliderCaptchaViewController` / SwiftUI `SliderCaptchaView` |
| Kotlin | `SliderSession(phone)` | `client.sendSmsCodeWithSlider(phone, session)` | `SliderCaptchaDialog.show(activity, session) { result -> ... }` |
| ArkTS | `new SliderSession(phone)` | `await client.sendSmsCodeWithSlider(phone, session)` | ArkUI `SliderCaptchaView({ session, onResult })` |
| Python | `SliderSession(phone)` | `client.send_sms_code_with_slider(phone, session)` | 由宿主提供 WebView |
| Go | `NewSliderSession(phone)` | `client.SendSMSCodeWithSlider(ctx, phone, session)` | 由宿主提供 WebView |
| PHP | `new SliderSession($phone)` | `$client->sendSmsCodeWithSlider($phone, $session)` | 由宿主提供 WebView |

### iOS / SwiftUI

```swift
// 用户点击“获取验证码”时创建，保存到当前登录视图状态。
let slider = try SliderSession(phone: phone)
// 在已有 sheet / fullScreenCover 中展示：
SliderCaptchaView(session: slider) { result in
    switch result {
    case .success(let completed):
        Task {
            do { _ = try await client.sendSMSCode(phone: phone, slider: completed) }
            catch { /* 展示 SDK 错误；不要自动重发 */ }
        }
    case .failure:
        break // 用户取消、超时或页面失败；由宿主关闭 sheet 并提示
    }
}
```

UIKit 可以直接 `present(SliderCaptchaViewController(session: slider, completion: ...), animated: true)`。SDK 使用隔离的 WKWebView 数据存储，通过本机自定义 scheme 加载内置页面；回调校验主 frame、页面来源和本次随机标识。Apple Watch 目标仅包含核心会话和短信接口，滑块交互需在配对 iPhone 上完成。

### Android

```kotlin
val slider = SliderSession(phone)
SliderCaptchaDialog.show(activity, slider) { result ->
    result.onSuccess { completed ->
        // 在宿主现有的 IO 线程/协程中执行同步网络方法。
        ioExecutor.execute {
            try { client.sendSmsCodeWithSlider(phone, completed) }
            catch (error: Exception) { /* 在主线程展示错误，不自动重发 */ }
        }
    }
}
```

轻量页面通过 `loadDataWithBaseURL` 绑定 SDK 自有的 appassets 来源，不冒用奇瑞或腾讯域名。需要宿主的 INTERNET 权限、AndroidX，以及支持 `WEB_MESSAGE_LISTENER` 的 Android System WebView。AAR 独立文件不携带传递依赖，手动集成 AAR 时同时添加 `androidx.webkit:webkit:1.12.1`。SDK 不回退到无来源限制的 `addJavascriptInterface`。在 Activity 销毁时 dismiss 返回的 Dialog；用户返回、取消与页面加载失败均不会触发短信。

### HarmonyOS

```typescript
SliderCaptchaView({
  session: this.sliderSession,
  onResult: (completed: SliderSession | null, error: string) => {
    if (completed !== null) {
      this.client.sendSmsCodeWithSlider(this.phone, completed)
        .catch(() => { /* 显示错误，不自动重发 */ });
    }
    // 使用宿主既有导航/弹层状态关闭验证页面。
  }
})
```

组件从 HAR 的 rawfile 加载内置页面，通过文档开始脚本初始化本次随机标识，使用 ArkWeb 的 proxy 来源白名单、调用 frame URL 和随机标识检查（API 12+），不改变宿主路由。用户返回时宿主移除组件，会取消未完成的会话。HAR 的默认构建目标保持现有 SDK 配置。

### Python / Go / PHP 或自定义宿主页面

`descriptor()`（Go 为 `Descriptor()`）保留旧版官方页面描述，兼容既有接入。轻量接入使用新方法，返回 `html`、`source_url`、`bootstrap_script`：

| 端 | 生成并绑定一次轻量页面 |
|---|---|
| Python | `slider.prepare_lightweight(source_url)` |
| Go | `slider.PrepareLightweight(sourceURL)` |
| PHP | `$slider->prepareLightweight($sourceURL)` |
| Swift | `try slider.prepareLightweight(sourceURL: url)` |
| Kotlin | `slider.prepareLightweight(sourceURL)` |
| ArkTS | `slider.prepareLightweight(sourceURL)` |

```python
slider = SliderSession(phone)
page = slider.prepare_lightweight('http://127.0.0.1:54321/chery_slider.html')
# 宿主将 page['html'] 原样托管在上面的本机地址，提供 spBridge.postMessage 桥。
# 收到消息时以原生观察到的调用 frame URL 校验来源；成功后由用户的本次发送动作消费。
state = slider.accept_message(bridge_message, observed_frame_url)
if state == 'verified':
    client.send_sms_code_with_slider(phone, slider)
```

准备页面只允许以下 SDK 自有来源，不能绑定第三方网站：

- iOS：`chery-captcha://local/slider.html`，通过 WKURLSchemeHandler 提供本机 HTML。
- Android：`https://appassets.androidplatform.net/assets/chery_slider.html`，通过 loadDataWithBaseURL 提供本机 HTML。
- 鸿蒙：`resource://rawfile/chery_slider.html`，随 HAR 分发；组件自动提供文档初始化脚本。
- 本机宿主：`http://127.0.0.1:有效端口/chery_slider.html`；端口 1–65535，不允许查询参数。

每次准备生成随机 `bridge_nonce`，只接受匹配该来源与该 nonce 的消息。不要把返回的 HTML / bootstrap_script 作为普通日志输出。随机标识不转发到短信业务参数。一次 Session 只能准备一次页面；刷新或切换展示模式应创建新 Session。

后端语言不自动启动 Web 服务或图形界面。宿主仍需保留 Session、保护本地提交接口（来源校验、CSRF、一次消费），并从可信的原生调用上下文取得实际 frame URL。浏览器自行提交的 source_url 字符串不是来源证据；不能当作原生校验的替代。PHP 默认跨请求不会保留内存对象。

## 兼容旧版官方页面

三个移动端保留显式选择：

```swift
SliderCaptchaView(session: freshSession, presentation: .official) { result in /* ... */ }
```

```kotlin
SliderCaptchaDialog.show(activity, freshSession, SliderPresentation.OFFICIAL) { result -> /* ... */ }
```

```typescript
SliderCaptchaView({ session: this.freshSession, useOfficialPage: true, onResult: this.onResult })
```

默认轻量模式不加载原 H5 的 uni-app、vconsole、图片查看和统计资源；只动态加载官方 TJCaptcha.js 及其按需依赖。没有自动切回旧页面或自动重发短信的逻辑。

## 状态、失败和重试

- `pending → verified → consumed`；取消为 `cancelled`，五分钟本地上限到期为 `expired`。供应商/服务端的有效期可能更短。
- 绑定创建时的手机号；修改手机号需新建会话。错误手机号不会消费原会话。
- `consume` 在请求发送前执行。网络超时或业务拒绝后会话仍为 consumed，不能重放；检查短信收件和错误提示，再由用户决定重新验证/请求。
- 缺失 ticket/randstr、错误 platform、非零错误码、`terror_` / `trerror_` 加载失败降级票据、上下文不一致均拒绝。
- 核心不缓存、不输出证明；不要在宿主日志、崩溃报告或分析埋点中记录 proof、桥接原文或短信验证码。
- 旧的原始 proof 参数仍保留兼容，但绕过 Session 时调用方自行承担绑定、过期、来源和一次消费管理。

## 协议依据与验证范围

旧版兼容页面是 `https://hybrid-sapp.chery.cn/pages/switch/indexTX`，上下文为 `appkey=FFFF0000000001824788`、`scene=nc_register_h5`。静态原生桥与当前官方 H5 均使用 `spBridge` 的 `sliderCaptcha` / `dismiss` 消息。当前页面使用腾讯滑块，成功 data 包含 numeric `platform=4`、`ticket`、`randstr`；SDK 保留未知 JSON 字段并补齐上下文。不分发厂商 JS 或验证码求解器。

原生桥接实现遵循 [Android 来源限定 WebMessageListener](https://developer.android.com/reference/androidx/webkit/WebViewCompat#addWebMessageListener(android.webkit.WebView,java.lang.String,java.util.Set%3Cjava.lang.String%3E,androidx.webkit.WebViewCompat.WebMessageListener)) 与 [ArkWeb JS proxy 白名单](https://developer.huawei.com/consumer/en/doc/harmonyos-guides/web-in-page-app-function-invoking/)。

共享合成向量覆盖合法/无效证明、来源、取消与未知消息；各端另测绑定、消费及过期。Python/Go 有并发消费测试，Python 有消费后传输失败不重发测试。移动端构建不等于真机回调通过；轻量原型已由用户手动完成验证，并通过 SDK 得到短信接口 200、用户确认收件；这个结果来自 Mac 本机 HTTP 页面，不等于三个移动端完整登录均已实测。另用真实 macOS WebKit 验证了自定义 scheme 页面可以加载验证码与两图。iOS 目标、Android、鸿蒙已编译，移动设备的完整人工验证与登录仍待实测。纯协议自动生成验证数据不在本封装内。


v0.14.0 新增[可选无 WebView 路径](browserless-captcha.md)，不改变本页人工滑块组件的默认行为。


### 界面优化（v0.14.1）

轻量页面统一圆角卡片、浅深色主题、加载/完成状态及小屏布局；本机字体和触控目标兼顾可访问性。iOS、Android、HarmonyOS 提供统一标题与关闭入口，Android 使用居中圆角面板。腾讯拼图窗口保留官方样式，来源、nonce、一次性消费和短信调用方式不变。
