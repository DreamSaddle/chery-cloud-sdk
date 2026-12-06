# 智云互联 SDK（0.8.0）

六端独立的 `ZhiyunClient` 支持短信登录、设备短信验证、车辆列表、车况和车控。Swift适用于 iOS15+/watchOS8+/macOS12+，另有Python核心、Go、PHP、Android Kotlin和HarmonyOS ArkTS。使用智云 globalId，不能导入奇瑞汽车 app/NTSP token；不按 platform 自动切换。

```swift
import CheryVehicleSDK
let client = ZhiyunClient() // 创建后就将 exportSession() 安全保存，保持 deviceID 稳定
try await client.sendLoginCode(phone: phone)
try await client.login(phone: phone, code: loginCode)
let session = await client.exportSession() // 调用方保存到 Keychain
let cars = try await client.vehicles()
let state = try await client.vehicleState(vin: selectedVIN)
let ticket = try await client.submit(.engineStart(minutes: 5),
  vin: selectedVIN, credential: .nativePasswordless)
// 先持久化 ticket，再查询；受理不代表执行成功
let receipt = try await client.waitForReceipt(ticket)
// 确认 succeeded 后，需要熄火时显式 submit(.engineStop, ...)，再等待其回执
```

## 登录

用 `ZhiyunClient(session: savedSession)` 恢复。SDK不自动保存验证码、密码或登录态。

login 内部依次调用921和105。遇0843：调用 `sendDeviceCode(phone:)`，输入设备短信并 `verifyDevice(phone:code:)`，然后重新发送登录短信，使用**新登录验证码**登录，不复用已消费验证码。0406表示会话被其他登录替换，内存globalID会清空；调用方应保存最新会话。

## 指令

- `.findCar`、`.unlock`、`.lock`：寻车、解锁、闭锁。
- `.engineStart(minutes:)`、`.engineStop`：发动机启动/熄火；时长5/10/15分钟。
- `.airOn(temperature:minutes:airType:)`：开启或调温；`.airOff(airType:)`：关闭。当前仅airType=1经过验证，关闭空调可能同时关闭发动机。
- `.windowOpen`、`.windowVent`、`.windowClose`。
- `.sunroofOpen`、`.sunroofVent`、`.sunroofClose`。可选sunroofType来自真实车辆配置0/1；缺失时省略。
- `.electricTailgateOpen`、`.electricTailgateClose`：需电动尾门及服务器权限，本车机械后备箱不适用。

温度允许16–32℃，实际仅24/26℃请求验证过；支持范围需按车型核实。`nativePasswordless` 对应原App passwordType=2且省略safePasswd，由服务端决定资格。也支持 `.numericPIN(...)` 的原协议编码，本轮数字密码未验证通过，不应猜测或自动切换模式。

## 回执与重复提交保护

970需0200、result=1和非空seq才返回ticket。911需同时匹配VIN和seq；result=0成功、1失败。5，以及天窗4且hasAsy=0，返回 `requiresVehicleConfirmation`，不按文案判定成功。

提交网络错误/缺seq抛 `ZhiyunError.uncertain` 并阻止新控制。接受ticket后也阻止新控制，直至对应回执成功/失败。特殊回执需核对实车后调用 `acknowledgeVehicleChecked()` 才可继续。超时抛 `deadline(ticket)`；继续receipt/wait只查询，不重发970。服务端拒绝抛 `.service(code:message:)`，保留原文。

调用方必须在submit**之前**持久化“正在提交”标记，收到ticket后替换为ticket，以覆盖进程终止场景。重启后 `restoreTicket` 继续查询；只有提交标记但没有ticket时需核对实车，不得自动重发。SDK自身保护在内存中，不自动持久化。state、ticket、session和服务端原文不应直接上传日志。

## 验证范围

2026-11-29，本车解锁/闭锁、发动机启动及独立熄火、空调开启/调温请求/关闭均有匹配成功回执。车窗全开关闭、天窗操作有状态变化及特殊回执，待完整实车核对；车窗通风未观察到动作。机械尾门不适用电动接口。

实车证据来自Python协议验证工具；各端封装通过离线协议测试及原生构建，尚未用各端新客户端重新控车。封装测试不会自动操作实车。

## 各端接入

以下示例均会发送真实启动指令，只在使用者明确操作时调用；`vin` 为用户在vehicles中选择的车辆，不默认第一辆。`session` 使用各端专用会话格式，不改变既有奇瑞汽车缓存格式，不含账号、验证码或PIN。必须把device ID和global ID安全持久化，不记录在日志。

Python核心：

```python
from chery_vehicle_sdk import ZhiyunClient, ZhiyunSession
client = ZhiyunClient(session=saved_zhiyun_session)  # 新建时可省略session
client.send_login_code(phone)
client.login(phone, login_code)
session = client.export_session().to_dict()  # 安全存储；恢复用ZhiyunSession.from_dict
cars = client.vehicles()
ticket = client.submit('engine_on', vin, minutes=5, credential='native_passwordless')
result = client.wait_for_receipt(ticket)
```

Go：

```go
client, err := cherysdk.NewZhiyunClient(savedZhiyunSession, nil)
if err != nil { return err }
// 按需SendLoginCode(ctx, phone)和Login(ctx, phone, code)，再安全保存ExportSession()
ticket, err := client.Submit(ctx,
    cherysdk.ZhiyunCommand{Action: "engine_on", Minutes: 5}, vin,
    cherysdk.ZhiyunCredential{Mode: "native_passwordless"})
if err != nil { return err }
result, err := client.WaitForReceipt(ctx, ticket, 65*time.Second, 5*time.Second)
```

PHP：

```php
$client = new \CheryVehicleSDK\ZhiyunClient($savedZhiyunSession);
$client->sendLoginCode($phone);
$client->login($phone, $code);
$ticket = $client->submit('engine_on', $vin, 'native_passwordless', ['minutes'=>5]);
$result = $client->waitForReceipt($ticket);
```

Android Kotlin（同步阻塞API，必须在后台线程使用）：

```kotlin
val client = ZhiyunClient(savedZhiyunSession)
client.sendLoginCode(phone)
client.login(phone, code)
val ticket = client.submit(ZhiyunCommand("engine_on", minutes=5), vin, "native_passwordless")
val result = client.waitForReceipt(ticket)
```

HarmonyOS ArkTS：

```typescript
import { ZhiyunClient, ZhiyunCommand } from '@q10283245/chery-vehicle-sdk';
const client = new ZhiyunClient(savedZhiyunSession);
await client.sendLoginCode(phone);
await client.login(phone, code);
const ticket = await client.submit(new ZhiyunCommand('engine_on', 5), vin, 'native_passwordless');
const result = await client.waitForReceipt(ticket);
```

除Swift的类型化enum外，其他端action使用 [跨语言合成向量](../protocol/zhiyun_vectors.json) 中的名称。空调需提供真实airType；目前只支持已验证的1，不将其他车型默认当作1。Go结构参数需显式传Minutes/Temperature/AirType；Python/PHP/Kotlin/ArkTS的默认测试参数为5分钟、24℃、airType=1，应用必须先核对车辆配置。

同一client顺序使用，不共享给并发控制任务。Go/Kotlin内部串行；Swift/ArkTS/Python会拒绝重叠操作。PHP同步使用。所有端都区分受理、成功、失败、待查询与待实车确认；超时/不确定时不自动重发。

Python的ticket.to_dict、PHP的ticket.toArray、Kotlin/ArkTS的ticket.toJson、Swift Codable、Go json.Marshal用于安全持久化。重启后使用restoreTicket/restore_ticket并继续查询；出现缺序号的不确定提交则先核对实车。

## 发布验证

实车验证使用Python协议工具，已有成功的发动机启动/独立熄火、门锁及空调回执。各端新封装做离线合成测试；Android AAR、Harmony HAR、Swift iOS构建与各语言测试的结果在本次发布说明记录。不同车型、数字PIN、16–32℃完整温区与长期会话共存未获得实车验证。不得把16种请求封装等同于本车16项能力全部可用。

## 权限与后备箱解锁

0.8.0 新增 `permissions(vin)`，实际请求服务972，并新增独立 `trunk_unlock` / Swift `.trunkUnlock` 的1106后备箱解锁动作。电动尾门仍为1108开关，两者不能混用。动力与权限/硬件分离解析见 [权限与车型能力](vehicle-capabilities.md)。
