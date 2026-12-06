# 混动车况电量（0.7.1）

风云A8混动车况的奇瑞DTSP响应包含字符串字段 `electricitySurplus`（电量百分比）和 `electricitymileage`（纯电续航公里数）。此前Python/Go/PHP摘要仅包含燃油字段，Swift/Kotlin/ArkTS返回原始JSON；显示端只读取既有摘要或只接受JSON数字时，电量会缺失。

0.7.1 增加统一能源映射：

| 标准字段 | 原始字段 | 类型与单位 |
|---|---|---|
| `battery_percent` | `electricitySurplus` | 数字或空值，0–100% |
| `electric_range` | `electricitymileage` | 数字或空值，公里 |

接受普通十进制字符串和JSON数字；0%/0公里有效。缺失、null、布尔、负数、非有限值及无效文本保持空值，不用0伪装缺失。电量超过100也为空。不从remainingCharge（充电相关字段）或12V电压推测动力电池SOC。没有仅限纯电车型的判断，混动车型也可读取。

旧fuel_percent和remaining_range的值、类型、语义不变；原始state/values/to_dict中的字段保持原样。这是向后兼容的新映射，现有界面需要使用下面的标准摘要或能源对象。仅更新SDK不能改变第三方界面硬编码的油量卡片。

## Python核心

```python
state = client.state(vin)
summary = state.summary()
battery = summary['battery_percent']  # float或None；判断 is not None，不能 if battery
range_km = summary['electric_range']
# 也可使用state.energy，或对原始dict使用vehicle_energy(raw)
```

## Go

```go
state, err := client.State(ctx, vin)
if err != nil { return err }
energy := state.Energy()
if energy.BatteryPercent != nil { percent := *energy.BatteryPercent; _ = percent }
// energy.ElectricRange是*float64；JSON字段battery_percent/electric_range未知时为null。
// state.Summary()也已增加这两个标准字段，值为float64或nil。
```

## PHP

```php
$state = $client->state($vin);
$summary = $state->summary();
$battery = $summary['battery_percent']; // float或null，0.0有效
$energy = $state->energy(); // VehicleEnergy，batteryPercent和electricRange
```

## Swift（iOS/watchOS/macOS）

```swift
let state = try await client.state(vin: vin)
let energy = state.energy
if let percent = energy.batteryPercent { /* 显示百分比，0同样显示 */ }
let electricRange = energy.electricRange
// VehicleEnergy(state: state)等价；energy.values/Codable输出统一snake_case字段。
```

## Android Kotlin

```kotlin
import io.github.cheryvehiclesdk.energy
val raw = client.state(vin) // 网络请求放在后台线程
val energy = raw.energy
energy.batteryPercent?.let { percent -> /* 显示，0.0有效 */ }
val electricRange = energy.electricRange
// VehicleEnergy.fromState(raw)等价；toJson()输出统一字段。
```

## HarmonyOS ArkTS

```typescript
import { VehicleEnergy } from '@q10283245/chery-vehicle-sdk';
const raw = await client.state(vin);
const energy = VehicleEnergy.fromState(raw);
if (energy.batteryPercent !== null) { /* 显示 */ }
const electricRange = energy.electricRange;
```

能源对象没有联网和车控副作用。其数值是云端快照，应同时展示或保留车况time，不代表车辆此刻的实时状态。这里仅确认两个原始字段含义，不把hhMileage自动定义为所有车型的综合续航。

## 验证

六端使用同一组18种合成输入，覆盖字符串、数字、0%、缺失、无效占位符、范围校验、布尔/嵌套值与旧燃油字段兼容。生成检查：`python tools/generate_energy_vectors.py --check`。

本人授权的风云A8通过奇瑞DTSP只读查询验证，Python新版摘要能够将真实响应中的字符串电量及续航映射为数值，原始字段保持不变。各原生端通过离线测试与构建，不代表已更新用户手机上的第三方显示界面。真实VIN、账号、原始车况和登录态不在测试向量中。
