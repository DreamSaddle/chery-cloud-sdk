# 胎压告警与低压电瓶状态（开发版）

六端新增纯解析入口，将同一份原始车况转换为统一健康状态。无网络、无车控、无自动唤醒，不更改原始响应、原有summary或动力电池energy字段。选择正确的协议后调用；不要从字段名或车名猜测协议。

| 端 | 入口 |
| --- | --- |
| Python | `vehicle_health(raw, protocol, battery_mapping=None)`，从包直接导入 |
| Go | `NormalizeVehicleHealth(raw, protocol, batteryMapping)`，返回对象及error |
| PHP | `VehicleHealth::normalize($raw, $protocol, $batteryMapping=[])` |
| Swift | `VehicleHealth.normalize(raw, protocolName: protocol, batteryMapping: [:])`，throws |
| Kotlin | `VehicleHealth.normalize(raw, protocol, batteryMapping=emptyMap())` |
| Harmony | `VehicleHealth.normalize(raw, protocol, batteryMapping={})` |

protocol接受 `ntsp`、`dtsp`、`stsp`、`zhiyun0300`、`qq`。奇瑞车辆的platform=0/1/2分别选择ntsp/dtsp/stsp；智云和QQ客户端使用其显式协议名。Python/Go/PHP状态包装对象传入values；Swift/Kotlin/Harmony传入state返回的JSON对象。切换账号或VIN后使用新快照，不拼接旧车告警。输出未将fetched_at当成实车上报时间，调用方应保留原车况时间并标识过期数据。

## 返回结构

```json
{
  "schema_version":1,
  "protocol":"ntsp",
  "tyres":[
    {
      "position":"front_left",
      "pressure_kpa":250,
      "temperature_c":35,
      "pressure_source":"lFrontTyre",
      "temperature_source":"lFrontTyreTemp",
      "alarm_source":"lFrontTyreCall",
      "alarm_raw":"2",
      "alarm_code":"2",
      "alarm_name":"low_pressure",
      "conditions":["low_pressure"],
      "warning":true,
      "low_alarm_source":"lFrontTyreLowCall",
      "low_alarm_raw":null,
      "low_pressure_warning":null,
      "status":"warning"
    }
  ],
  "tyre_warning":true,
  "low_voltage_battery":{
    "mapping_configured":false,
    "voltage_v":null,
    "soc_percent":null,
    "low_voltage_warning":null,
    "status":"unknown",
    "source_fields":{},
    "reason":"unmapped"
  }
}
```

示例只展示一个轮胎；实际固定返回左前、右前、左后、右后四条，position依次为front_left/front_right/rear_left/rear_right。每轮均保留告警原始值和来源，不把未知值转成正常。tyre_warning在任意轮明确告警时为true，四轮完整且均明确正常时为false，其他情况为null。low_pressure_warning表示辅助LowCall字段的异常标记，不能代替完整胎压告警；仅有辅助正常字段不能证明其他告警均正常。

## 字段、单位和平台区别

NTSP/DTSP优先使用leftFrontTyrekPa/rightFrontTyrekPa/leftRearTyrekPa/rightRearTyrekPa。显式字段存在但值无效（包括null）时，不回退到可能过期的legacy数据。没有显式kPa字段时，使用lFrontTyre/rFrontTyre/lRearTyre/rRearTyre；缺少tyreUnit时沿原协议使用bar，明确的bar/kPa/psi分别换算为kPa，未知单位不猜测。温度使用lFrontTyreTemp等字段，统一摄氏度。

STSP使用lfbfPsi/rhbfPsi/lfatPsi/rhatPsi，对应原App直接进入bar字段的读数，统一乘100为kPa；名称含Psi不意味着响应实际使用psi。历史只读样本四轮均为2.8，与原App的bar字段一致。温度使用leftFrontTireTemperature/rightFrontTireTemperature/leftBackTireTemperature/rightBackTireTemperature。

数值解析拒绝布尔、空串、NaN、Infinity、十六进制哨兵与越界值；压力接收0–1000kPa，温度接收-60–150℃，这些是解析有效性边界，**不是推荐胎压或报警阈值**。0值保留，不以真假判断数据是否存在。

## 告警枚举

NTSP/DTSP的lFrontTyreCall/rFrontTyreCall/lRearTyreCall/rRearTyreCall：

| 码 | conditions |
| --- | --- |
| 0 | 空，正常 |
| 1 | rapid_loss |
| 2 | low_pressure |
| 3 | high_pressure |
| 4 | high_temperature |
| 5 | sensor_fault |
| 6 | high_pressure + high_temperature |
| 7 | low_pressure + high_temperature |
| 8 | high_temperature + sensor_fault |
| 9 | low_pressure + sensor_fault |
| 10 | low_pressure + high_temperature + sensor_fault |
| 11 | high_pressure + sensor_fault |
| 12 | high_pressure + high_temperature，原枚举变体HIGH_PRESSURE_HIGH_TEMP_2，不擅自增加sensor_fault |
| 13 | rapid_loss + sensor_fault |
| 14 | rapid_loss + high_temperature |
| 15 | rapid_loss + high_temperature + sensor_fault |
| 255、其他未知值 | unknown，不当作正常 |

辅助字段为lFrontTyreLowCall/rFrontTyreLowCall/lBackTyreLowCall/rBackTyreLowCall：0=辅助正常、1=abnormal、2=low_pressure、255/未知=unknown。本实现直接读取四个独立原字段，不复制旧Java模型中右后字段SerializedName误指左前的行为。

智云仅从当前原包确认0正常、1–5异常，因此这些值只返回abnormal，不套用奇瑞的具体漏气/高温/传感器枚举；其他码unknown。当前未确认智云辅助LowCall的独立映射。

QQ当前保留相同名字的原始胎压/胎温和告警值，但告警枚举尚未核实，warning保持unknown。STSP只有压力值，没有在当前响应中确认可直接使用的告警枚举。原App的changeTyreCall将压力≤1.8映射成“传感器故障”，本SDK不沿用该推断，也不把缺失压力当正常。STSP/QQ的unknown不代表没有告警能力或硬件。

## 燃油车12V电瓶：显式绑定，当前无通用云端映射

当前原包和历史车况**尚未确认可通用的12V电压、电量百分比、亏电告警字段**。STSP batteryVoltage在原App中进入totalVoltage，且样本为null；totalVoltage、chargeVoltage、electricitySurplus、soc等也不能直接当作12V电瓶。默认所有低压电瓶值为null、reason=unmapped，不声称已经从云端取得真实电瓶状态。

为避免以后换车型还需修改六端API，统一提供可选battery_mapping。只在调用方已经核实来源后绑定；下面的auxV/auxSoc/auxWarning均为**合成字段名，不是已发现的奇瑞接口字段**：

```python
from chery_vehicle_sdk import vehicle_health
mapping = {
    "voltage_field":"auxV", "voltage_unit":"mV",
    "soc_field":"auxSoc",
    "warning_field":"auxWarning", "warning_active":"1", "warning_normal":"0"
}
health = vehicle_health(
    {"auxV":"12600", "auxSoc":"75", "auxWarning":"0"},
    "ntsp", mapping)
# voltage_v=12.6，soc_percent=75，low_voltage_warning=False。
# 没有soc_field时，绝不根据12.6V估算百分比。
```

六端映射键一致：voltage_field必须同时指定voltage_unit=V或mV；soc_field可单独绑定；warning_field/active/normal三项必须一起指定，且正常与告警码不同。字段名仅接受ASCII标识符，未知映射键拒绝；输入数据缺失、哨兵或未知枚举仍为null。电压解析范围0–32V，SOC范围0–100，不自动判断充电状态、健康度、寿命或剩余启动次数。电瓶status只根据明确的告警码决定，单有电压时仍为unknown。

该映射是调用方的来源声明，不会证明字段语义。不要仅因读数接近12V就绑定，也不要把动力电池SOC绑定为低压电瓶SOC。

## 验证与维护

依据CHVConditionModelDeserializer、CHVTyreCall、CHVTyreLowCall、LdkStspUtil，以及智云MainPageCarViewsManager的告警分支核实。当前六端共享49条正例、9条错误配置反例，覆盖组合告警、哨兵、四轮聚合、协议隔离、单位优先级、原始数据不变与显式电瓶映射。没有新增实车请求，也未取得真实12V电瓶数据。

字段和枚举源为protocol/vehicle_health_spec.json；六端模板在tools/health_templates。使用 `python3 tools/generate_vehicle_health.py --check`（需要gofmt）与 `python3 tools/sync_vehicle_health_vectors.py --check` 检查生成物及独立测试向量一致性。
