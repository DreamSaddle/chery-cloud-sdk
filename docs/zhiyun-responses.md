# 智云返回规范（0.7.2）

六端新增可选的规范化适配层，旧vehicleState/vehicle_state、receipt返回和异常类型保持兼容。适配器只转换数据，不自动登录、重试、控车或改变指令状态。新增normalizedVehicleState会执行一次原有的911只读查询并校验响应VIN；已取得原始数据时可调用纯转换函数，避免重复查询。

所有规范返回包含 `schema_version: 1`、`protocol: "zhiyun0300"`。这是返回结构版本，不能替换请求中的0300协议版本。

## 车况

```json
{
  "schema_version": 1,
  "protocol": "zhiyun0300",
  "data_time": "2026-01-01 12:00:00",
  "online": true,
  "door_lock": "locked",
  "engine": "off",
  "air": "off",
  "odometer": 1234,
  "fuel_percent": 49,
  "remaining_range": 621,
  "battery_percent": null,
  "electric_range": null
}
```

上例是合成数据。字段规则：

| 规范字段 | 原始字段 | 类型与语义 |
|---|---|---|
| data_time | time | 原车况时间字符串；缺失为空，不用请求时间伪装车辆更新时间 |
| online | online | 0→false、1→true，其余null |
| door_lock | doorLock | 0→locked、1→unlocked，其余unknown |
| engine | engineState | 0→off、1→on，其余unknown |
| air | airState | **智云0→off、1→on**，不能复用NTSP摘要的原始编码 |
| odometer | odometer | 数字/null，公里 |
| fuel_percent | oilSurplus | 数字/null，0–100% |
| remaining_range | mileageSurplus | 数字/null，原厂剩余续航公里数，不擅自定义成混动综合续航 |
| battery_percent | electricitySurplus | 数字/null，0–100%，未上报则null |
| electric_range | electricitymileage | 数字/null，纯电续航公里数 |

数值解析沿用能源规范：十进制字符串和JSON数字均可，0保留；缺失、布尔、非有限、负数、越界百分比和无效占位符为空。燃油车未上报电量时不显示成0%。标志接受字符串或数字0/1，未知不默认关闭/闭锁。

规范车况不自动包含VIN、经纬度、车牌或未知原厂字段；原始返回仍可单独查询/保留。胎压、车窗等尚未纳入本结构的厂家差异字段可继续从原始车况读取。这里没有把快照变成实时状态，也不根据最近控制文案覆盖车况字段。

## 车控回执

```json
{
  "schema_version": 1,
  "protocol": "zhiyun0300",
  "status": "success",
  "result_code": "0",
  "message": "车辆发动机已启动",
  "data_time": "2026-01-01 12:00:00",
  "succeeded": true,
  "requires_vehicle_confirmation": false,
  "vehicle_state": {}
}
```

`vehicle_state`在实际返回中为上一节的完整规范车况；示例省略字段。`result_code`是原厂回执字符串，不是HTTP状态或提交结果。

| status | 含义 |
|---|---|
| success | 已有匹配VIN和seq的成功回执；succeeded=true |
| failed | 已有匹配执行失败回执，保留原厂message |
| pending | 仍在等待，或当前返回的是其他指令的旧回执 |
| requires_vehicle_confirmation | 特殊终结回执，需要核对实车，不算成功 |

只有success的succeeded为true。特殊5和天窗4/hasAsy=0保留需实车确认状态。旧回执已在原receipt逻辑中按VIN和seq过滤；规范层不会重新从原始msg推导成功。页面按status显示，不根据result_code或message独自判定。

submit仍返回原ZhiyunTicket，只表示已受理，不能展示成success；持久化ticket和继续查询方式不变。网络不确定、超时及特殊回执下的重复提交保护不变。序号和完整VIN不额外复制到规范展示结构，需恢复查询时仍使用原ticket。

## 业务错误

```json
{"schema_version":1,"protocol":"zhiyun0300","status":"error","error_kind":"service","code":"0838","message":"无操作权限","automatic_retry":false}
```

code保留字符串和前导0，message保留服务端业务提示。此对象只表示异常，不能作为车辆执行回执。automatic_retry始终false；不自动更换密码方式、重新登录或重发车控。原异常仍可处理；平台原生输入/传输异常保持原类型，本适配器不把所有任意异常都猜成智云业务错误。服务端文字可能含敏感信息，不自动上传日志。

## 各端调用

Python：

```python
try:
    state = client.normalized_vehicle_state(vin)
except ZhiyunError as error:
    response = error.normalized()
# 已有raw时：normalize_zhiyun_state(raw)
receipt = client.receipt(ticket)
response = receipt.normalized()
```

Go：

```go
state, err := client.NormalizedVehicleState(ctx, vin)
// 已有raw时：cherysdk.NormalizeZhiyunState(raw)
receipt, err := client.Receipt(ctx, ticket)
response := receipt.Normalized()
// *ZhiyunError也有Normalized()。
```

PHP：

```php
$state = $client->normalizedVehicleState($vin);
$response = $client->normalizedReceipt($ticket);
// 已有数据：ZhiyunResponses::state($raw)、::receipt($receipt)、::error($error)
```

Swift：

```swift
let state = try await client.normalizedVehicleState(vin: vin)
let receipt = try await client.receipt(ticket)
let response = receipt.normalized
// 已有raw：ZhiyunResponses.state(raw)；ZhiyunError实例使用error.normalized。
```

Kotlin（网络接口仍需后台线程）：

```kotlin
import io.github.cheryvehiclesdk.normalized
import io.github.cheryvehiclesdk.normalizedVehicleState
val state = client.normalizedVehicleState(vin)
val response = client.receipt(ticket).normalized()
// 纯转换：ZhiyunResponses.state(raw)、receipt(receipt)、error(error)
```

ArkTS：

```typescript
import { ZhiyunResponses } from '@q10283245/chery-vehicle-sdk';
const state = await client.normalizedVehicleState(vin);
const response = (await client.receipt(ticket)).normalized();
// 纯转换：ZhiyunResponses.state(raw)；ZhiyunError实例使用error.normalized()。
```

六端使用同一组车况/回执合成向量，检查布尔/数字/空值、空调方向、0值、未知状态、原始数据不变、错误前导0和旧回执不会成功。CI执行 `python tools/generate_zhiyun_response_vectors.py --check`。本轮为返回格式的离线验证，不发送实车控制指令。
