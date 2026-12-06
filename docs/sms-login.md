# 短信验证码登录

六种语言都增加了两个显式方法：发送一条登录短信、用用户收到的验证码登录。它们复用原来的 App 请求加密与鉴权服务；不会调用密码 AES 参数接口，不会自动发送第二条短信。

| 客户端 | 发送短信 | 验证码登录 |
|---|---|---|
| Python | `send_sms_code(phone, slide_verify_param=proof)` | `login_sms(phone, code)` |
| Go | `SendSMSCode(ctx, phone, proof)` | `LoginSMS(ctx, phone, code)` |
| PHP | `sendSmsCode($phone, $proof)` | `loginSms($phone, $code)` |
| Swift | `sendSMSCode(phone:slideVerifyParam:)` | `loginSMS(phone:code:)` |
| Kotlin | `sendSmsCode(phone, proof)` | `loginSms(phone, code)` |
| ArkTS | `sendSmsCode(phone, proof)` | `loginSms(phone, code)` |

## 调用流程

1. 宿主应用展示合法滑块验证流程，获得完整结果对象。静态 App 流程通过 `sliderCaptcha` JS bridge 取得对象，再补 `appkey` / `scene`；传入 SDK 前应保留这些字段及原有未知字段。
2. 用户主动请求短信时调用发送方法，完整透传该对象。没有验证结果时可传 null，但这不保证服务端接受；后端校验结果仍是最终依据。v0.13.0 的轻量[滑块验证组件](slider-captcha.md)提供 iOS / Android / HarmonyOS 页面、六端会话校验及一次性发送衔接；v0.14.0 另提供显式选择的[无 WebView 实验路径](browserless-captcha.md)，不提供短信读取功能。
3. 用户收到验证码后，作为字符串传给登录方法，保留前导零。依据 App 的输入校验只做至少 4 字符及非空检查，不猜测“必须 6 位”。具体有效格式、有效期与次数由服务端判定。
4. 成功返回有效 accessToken 后才替换账号会话，并清空旧 SDK token；随后车辆查询会为新账号交换 SDK token。失败保留原会话；验证码和滑块结果不写入 session/cache。

```python
client.send_sms_code(phone_from_user, slide_verify_param=slider_result)
client.login_sms(phone_from_user, code_from_user)
cars = client.vehicles()
```

Python CLI 同样支持交互输入，验证码和滑块 JSON 隐藏输入，不进入命令行参数：

```sh
chery-sdk sms-send
chery-sdk login-sms
```

使用密码登录仍为原 `login` / `Login`。Go、PHP、Swift、Kotlin、ArkTS 的验证码登录有可选 `deviceModel` 参数（Python 为 `device_model`），默认沿用已知 profile 的 `Google`。该字段在原 App 实际来自 Android **品牌**；SDK 不把它误设为 Pixel 型号。

## 线上边界

发送短信是有副作用的请求。服务端限流/滑块拒绝会按现有错误类型返回；网络超时可能已发送，调用方不要盲目重试，应提示用户检查收件并等待服务端允许重发。SDK 不在请求短信或消耗验证码时自动刷新旧账号鉴权、自动重试、控车。

轻量原型已在 Mac 本机页面完成人工验证，并通过 SDK 得到短信接口 200、用户确认收件。此结果不等于三个移动端均已完成真实账号登录；移动端完整人工验证与登录仍需真机验收。手机与服务器共用 token 的共存行为也没有因此得到验证。

## 静态协议依据

下列来自已有 Android 3.7.4 AOT 分析，未分发厂商反编译文件：

- `CommonApiService.fetchVerifyCode`，入口 `0x12cfcec`：`POST api/v1/common/mobile/sms`；body 为 `mobile`、`template=register_verification_code`、`slideVerifyParam`、`version=App版本`。服务为 USER_AUTH_SERVICE，沿用现有 Config.auth_base。
- `LoginApiService.verifyCodeLogin`，入口 `0x1388f40`：`POST api/v1/uaa/mobile/mobile-code-login`；body 仅为 `mobile`、`verificationCode`、`source=20`、`deviceModel`、`deviceType=android`、`deviceId`。不添加密码登录的 `client_id` 或 `deviceCode`。
- `LoginViewModel.verify`，`0x1253984..0x125399c`：取验证码字符串长度并比较 4；无“恰好 6 位”的证据。
- `SPSwitchWebView` 回调 `0x1aeff40`：`sliderCaptcha` 的 data cast 为 map，追加 appkey/scene 后回调；因此该参数是对象而非固定 token 字符串。

离线测试会解密实际请求信封，核对路径、字段、字符串验证码前导零、成功换会话、失败保留会话和不重发。静态证据与模拟测试不等于真实账号登录成功。

## 本轮离线验证

Python 23 项、Swift 13 项、Android 14 项单元测试，Go 测试/vet、PHP 49 条检查、ArkTS 源码契约测试通过；Android release AAR 与 lint、HarmonyOS release HAR、Apple Watch 目标编译通过。鸿蒙契约测试模拟系统 crypto/HTTP，原生运行仍需真机验证。
