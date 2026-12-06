# 奇瑞QQ验证码登录

六端提供相同的QQ验证码登录流程。协议基于安卓QQ 1.0.11的登录接口，使用兼容请求头platform=7；它独立于原有奇瑞汽车、智云登录，不把其请求封装、旧账号鉴权头或车控密码附到QQ登录请求。

## 流程与接口

| 语言 | 取图片验证码（返回Base64字符串） | 发送一次短信 | 短信登录 |
| --- | --- | --- | --- |
| Python | `qq_image_challenge(phone)` | `send_qq_sms(phone, image_code)` | `login_qq_sms(phone, code)` |
| Go | `QQImageChallenge(ctx, phone)` | `SendQQSMS(ctx, phone, imageCode)` | `LoginQQSMS(ctx, phone, code)` |
| PHP | `qqImageChallenge(phone)` | `sendQQSMS(phone, imageCode)` | `loginQQSMS(phone, code)` |
| Swift | `qqImageChallenge(phone:)` | `sendQQSMS(phone:imageCode:)` | `loginQQSMS(phone:code:)` |
| Kotlin | `qqImageChallenge(phone)` | `sendQQSMS(phone, imageCode)` | `loginQQSMS(phone, code)` |
| ArkTS | `qqImageChallenge(phone)` | `sendQQSMS(phone, imageCode)` | `loginQQSMS(phone, code)` |

同一客户端实例依次完成：获取图片、展示给用户人工填写、提交图片答案发送短信、提交短信验证码。图片可能过期，错误会保留服务端业务码和提示；没有自动识别、自动重发或自动刷新验证码。手机号仅接受11位数字，短信验证码为4至8位数字字符串，保留前导零。

```python
from chery_vehicle_sdk import CheryClient

with CheryClient() as client:
    image_base64 = client.qq_image_challenge(phone)
    # 在调用方UI显示图片，取得用户输入的image_answer。
    client.send_qq_sms(phone, image_answer)
    # 取得手机收到的sms_code，不写入配置或日志。
    client.login_qq_sms(phone, sms_code)
    state = client.read_ntsp_state(vin)
```

Swift：

```swift
let client = try CheryClient(config: .bundled())
let imageBase64 = try await client.qqImageChallenge(phone: phone)
// 展示图片，并由用户输入imageAnswer和稍后收到的smsCode。
try await client.sendQQSMS(phone: phone, imageCode: imageAnswer)
try await client.loginQQSMS(phone: phone, code: smsCode)
let state = try await client.readNtspState(vin: vin)
```

## 登录态与换票

登录成功后保留当前本地设备ID，更新手机号和账号token，清除旧SDK会话及旧控制凭证。Python/Go/PHP沿用现有store；Swift/Kotlin/ArkTS沿用各自已有的会话导出/导入机制。仅保存账号token与非null有效期，不保存密码、图片答案、短信验证码或QQ refreshToken。

首次NTSP读取自动通过BFF的`web/chery/car-service/v2/car-appsdk/getTspSdkToken`换票，再调用NTSP车况接口。本人授权实测已验证QQ账号token能换票并读取QQ3；该结论不代表Sirius换票入口可用。公开Python接口已完整联网验证：获取图片、人工填写图片答案、发送一次短信、短信登录、自动换票、读取QQ3车况，以及使用抓包确认的车型和角色参数读取权限。六端通过相同合成加密/签名向量及模拟登录流程核对；这不代表六端均已实车验证。

QQ的刷新令牌协议尚未验证，因此不把QQ refreshToken交给原奇瑞刷新接口。QQ账号token过期或被服务端撤销后，重新完成QQ登录。接口失败时不自动重发登录或短信请求；登录响应不合法时保留原会话。

## 当前车辆发现边界

本次QQ3已通过[QQ专用车辆列表](qq-vehicles.md)在车主账号下自动发现；授权账号仍可能返回空列表，需保留显式VIN方式。已有BFF车辆列表未包含该QQ3，不能把旧`vehicles()`当作QQ完整列表。获取列表中的`vinCode`后，可调用[显式VIN只读入口](ntsp-explicit-read.md)和[QQ车控入口](qq-controls.md)。登录本身不会发送控制。

## 协议与测试

账号服务使用`https://qq-app.mychery.com`：图片为`/iapp/user/generateValidateCode`，短信为`/iapp/user/sms/send/withImage`，登录为`/iapp/user/loginWithBody2`。手机号与登录验证码进行固定客户端AES-CBC/PKCS7/Base64字段加密，短信发送的图片答案为明文JSON字段；请求按原生标量排序规则做MD5签名。固定协议参数不代表用户授权。

共享合成向量位于`protocol/qq_login_vectors.json`；`python3 tools/generate_qq_login_vectors.py --check`检查六端测试副本一致性。向量不含个人账号、真实验证码、车辆数据或会话令牌。


### 生产环境签名修正（v0.14.1）

QQ 1.0.11 的原生 `CryptoUtil.getCryptoKey` 将 dev/sit/uat 与生产分支区分。此前 SDK 误选测试环境常量，生产服务器在登录入口返回 HTTP 401；取图、发短信成功不能证明登录签名正确。六端现统一按包内 QQ 生产分支签名，并更新对应离线向量。不切换登录路径，不重试或重放已有短信验证码。修正后已使用用户指定账号完成真实图片验证、短信发送、短信登录和车辆列表查询：登录与列表均为 HTTP 200 / code=0；授权账号列表为空不等于登录失败。本次未操作车辆。
