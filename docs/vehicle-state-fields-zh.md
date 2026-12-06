# 车辆状态 JSON 字段中文对照（SDK v0.15.0）

本表依据当前 SDK 解析代码、共享健康规范和现有协议文档整理。覆盖已封装的规范车况、能源、轮胎健康和常用原始字段；不是原厂所有车型原始字段的完整字典。原厂 JSON 会随平台、车型和配置变化，未列字段不代表无用或不存在。

## 先区分返回层

- `state` 返回的平台车况保留大量原始字段；Python/Go/PHP 的摘要不是原始 JSON 的逐字段翻译。Swift/Kotlin/ArkTS 各自使用原生对象和方法，不能假设所有端都直接返回同一摘要结构。
- 智云 `normalizedVehicleState` / `normalize_zhiyun_state` 有独立规范层；`vehicle_energy` 和 `vehicle_health` 是额外的纯解析结果，不会自动把所有字段塞进原厂 JSON。
- `null`、缺失、`unknown` 表示未知，不能显示成0、已关闭或正常；`0`本身可能是有效读数。字符串 `"0"` 与数字 `0` 在原始返回中都可能出现。
- 门锁、车门接触状态、尾门电机状态是不同字段。权限/硬件能力也不是车辆此刻状态，参见 [按车能力](chery-features.md)。
- 奇瑞 platform=0/1/2 对应 NTSP/DTSP/STSP；QQ和智云使用各自客户端。不要仅凭同名key套用同一枚举。

## 字段对照

### 规范车况

| JSON key / 路径 | 中文释义 | 单位/类型 | 说明 |
|---|---|---|---|
| `data_time` | 车辆数据时间 | 原响应时间格式 | 来自 time；不是本机请求完成时间 |
| `door_lock` | 门锁状态 | 枚举 | locked 已锁；unlocked 已解锁；unknown 未知；不代表车门关闭 |
| `engine` | 发动机状态 | 枚举 | on 开启；off 关闭；unknown 未知；不等于整车电源或增程器状态 |
| `air` | 空调状态 | 枚举 | on 开启；off 关闭；unknown 未知；按协议转换 |
| `odometer` | 累计里程 | km | 旧奇瑞摘要保留原类型；智云规范层转数字或 null |
| `fuel_percent` | 剩余油量 | % | 来自 oilSurplus；旧奇瑞摘要保留原类型 |
| `remaining_range` | 原厂剩余续航 | km | 来自 mileageSurplus；不统一定义成混动综合续航 |
| `battery_percent` | 动力电池剩余电量 | % | 来自 electricitySurplus；数字 0–100 或 null；不是12V电瓶 |
| `electric_range` | 纯电续航 | km | 来自 electricitymileage；非负数字或 null |
| `schema_version` | 规范结构版本 | 整数 | 智云规范车况/健康状态使用；不是所有原始响应都有 |
| `protocol` | 协议标识 | 字符串 | 例如 zhiyun0300；健康层支持 ntsp/dtsp/stsp/zhiyun0300/qq |
| `online` | 车辆在线状态 | bool/null | 智云规范层：原始0→false、1→true；其他null；不代表命令可执行 |

### 原始/包装字段

| JSON key / 路径 | 中文释义 | 单位/类型 | 说明 |
|---|---|---|---|
| `vin` | 车辆识别代号 | 字符串 | 敏感标识；Python to_dict 默认移除 |
| `time` | 车辆上报时间 | 原格式 | 快照时间；不要用 fetched_at 替代 |
| `fetched_at` | 本机取得快照时间 | Unix秒 | Python VehicleState 包装对象属性；不在原厂 values 内 |
| `doorLock` | 整车门锁状态 | 原码 | 奇瑞通用摘要0锁/1解锁；STSP原码1锁/2解锁，由SDK转换 |
| `engineState` | 发动机状态 | 原码 | 通用摘要/智云规范层0关/1开；不能外推所有整车电源字段 |
| `airState` | 空调状态 | 原码 | 奇瑞通用摘要0开/1关；智云规范层0关/1开；其他协议勿直接套用 |
| `odometer` | 累计里程 | km | 数字或数字字符串；原始类型保留 |
| `oilSurplus` | 剩余油量 | % | 原始字段；0有效，缺失不能显示0 |
| `mileageSurplus` | 剩余续航 | km | 保持原厂续航口径 |
| `electricitySurplus` | 动力电池SOC | % | 统一能源映射接受数字或十进制字符串 |
| `electricitymileage` | 纯电续航 | km | 大小写照抄；mileage首字母小写 |
| `averageFuel` | 平均油耗 | 待车型核实 | 原始字段已保留；不统一承诺为L/100km |
| `lat / lon` | 纬度 / 经度 | 原响应坐标 | 坐标系未在统一状态API中承诺；不要直接假定地图坐标系 |
| `tyreUnit` | 旧胎压字段单位 | bar/kPa/psi | 健康层缺失时按原协议bar；未知单位不猜 |
| `stspRawDoorLock` | STSP原始门锁码 | 原码 | 转换前值保留；1锁/2解锁 |
| `stspRawTrunkDoor` | STSP原始尾箱门码 | 原码 | 转换前1开/2关；转换后trunkDoor为1开/0关 |

### STSP映射

| JSON key / 路径 | 中文释义 | 单位/类型 | 说明 |
|---|---|---|---|
| `soc` | 电量百分比 | 见说明 | normalize_state → electricitySurplus；经纬度原名会移除，其他原字段保留 |
| `electricEnduranceMileage` | 纯电续航km | 见说明 | normalize_state → electricitymileage；经纬度原名会移除，其他原字段保留 |
| `latitude` | 纬度 | 见说明 | normalize_state → lat；经纬度原名会移除，其他原字段保留 |
| `longitude` | 经度 | 见说明 | normalize_state → lon；经纬度原名会移除，其他原字段保留 |

### 门窗原始字段

| JSON key / 路径 | 中文释义 | 单位/类型 | 说明 |
|---|---|---|---|
| `leftFrontDoor` | 左前车门 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `rightFrontDoor` | 右前车门 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `leftRearDoor` | 左后车门 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `rightRearDoor` | 右后车门 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `trunkDoor` | 尾箱门 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `leftFrontWindowState` | 左前车窗 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `rightFrontWindowState` | 右前车窗 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `leftRearWindowState` | 左后车窗 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `rightRearWindowState` | 右后车窗 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `windowStatus` | 整车车窗汇总 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |
| `liftgateState` | 电动尾门反馈 | 协议相关原码 | 非统一SDK枚举；须按平台/车型核实；缺失与哨兵值为未知；禁止用控制请求值反推状态 |

### 原始胎压

| JSON key / 路径 | 中文释义 | 单位/类型 | 说明 |
|---|---|---|---|
| `lFrontTyre` | 左前旧胎压 | tyreUnit指定 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `leftFrontTyrekPa` | 左前显式胎压 | kPa | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lFrontTyreTemp` | 左前胎温 | ℃ | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lFrontTyreCall` | 左前胎压告警 | 协议枚举 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lFrontTyreLowCall` | 左前辅助低压告警 | 协议枚举 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lfbfPsi` | 左前STSP胎压 | 按bar读数×100转kPa | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `leftFrontTireTemperature` | 左前STSP胎温 | ℃ | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rFrontTyre` | 右前旧胎压 | tyreUnit指定 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rightFrontTyrekPa` | 右前显式胎压 | kPa | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rFrontTyreTemp` | 右前胎温 | ℃ | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rFrontTyreCall` | 右前胎压告警 | 协议枚举 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rFrontTyreLowCall` | 右前辅助低压告警 | 协议枚举 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rhbfPsi` | 右前STSP胎压 | 按bar读数×100转kPa | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rightFrontTireTemperature` | 右前STSP胎温 | ℃ | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lRearTyre` | 左后旧胎压 | tyreUnit指定 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `leftRearTyrekPa` | 左后显式胎压 | kPa | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lRearTyreTemp` | 左后胎温 | ℃ | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lRearTyreCall` | 左后胎压告警 | 协议枚举 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lBackTyreLowCall` | 左后辅助低压告警 | 协议枚举 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `lfatPsi` | 左后STSP胎压 | 按bar读数×100转kPa | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `leftBackTireTemperature` | 左后STSP胎温 | ℃ | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rRearTyre` | 右后旧胎压 | tyreUnit指定 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rightRearTyrekPa` | 右后显式胎压 | kPa | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rRearTyreTemp` | 右后胎温 | ℃ | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rRearTyreCall` | 右后胎压告警 | 协议枚举 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rBackTyreLowCall` | 右后辅助低压告警 | 协议枚举 | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rhatPsi` | 右后STSP胎压 | 按bar读数×100转kPa | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |
| `rightBackTireTemperature` | 右后STSP胎温 | ℃ | 来源映射见 vehicle-health.md；不同协议不能共用告警枚举 |

### 统一健康状态

| JSON key / 路径 | 中文释义 | 单位/类型 | 说明 |
|---|---|---|---|
| `tyres` | 四轮健康状态 | 数组 | 固定左前、右前、左后、右后 |
| `tyres[].position` | 轮胎位置 | 枚举 | front_left左前/front_right右前/rear_left左后/rear_right右后 |
| `tyres[].pressure_kpa` | 胎压 | kPa | 数字/null；1bar=100kPa |
| `tyres[].temperature_c` | 胎温 | ℃ | 数字/null |
| `tyres[].pressure_source` | 胎压来源字段 | 字段名/null | 便于追溯转换来源 |
| `tyres[].temperature_source` | 胎温来源字段 | 字段名/null | 便于追溯转换来源 |
| `tyres[].alarm_source` | 主告警来源 | 字段名/null | 不代表该码已确认语义 |
| `tyres[].alarm_raw` | 主告警原值 | 原类型/null | 保留原码 |
| `tyres[].alarm_code` | 规范告警码 | 字符串/null | 未知码不解释成正常 |
| `tyres[].alarm_name` | 告警名称 | 英文枚举 | 组合码参见 vehicle-health.md |
| `tyres[].conditions` | 告警条件 | 数组 | rapid_loss快速漏气/low_pressure低压/high_pressure高压/high_temperature高温/sensor_fault传感器故障/abnormal异常/unknown未知 |
| `tyres[].warning` | 该轮明确告警 | bool/null | true异常/false明确正常/null未知 |
| `tyres[].low_alarm_source` | 辅助告警来源 | 字段名/null | 不能取代主告警 |
| `tyres[].low_alarm_raw` | 辅助告警原值 | 原类型/null | 原始保留 |
| `tyres[].low_pressure_warning` | 辅助低压异常标记 | bool/null | 并非全部胎压告警汇总 |
| `tyres[].status` | 该轮状态 | 枚举 | warning/normal/unknown |
| `tyre_warning` | 四轮综合告警 | bool/null | 任一明确异常true；四轮明确正常false；其余null |
| `low_voltage_battery.mapping_configured` | 是否显式绑定低压电瓶字段 | bool | 默认false |
| `low_voltage_battery.voltage_v` | 低压电瓶电压 | V | 默认null；需要已核实的显式字段绑定 |
| `low_voltage_battery.soc_percent` | 低压电瓶电量 | % | 默认null；不由电压估算 |
| `low_voltage_battery.low_voltage_warning` | 低压电瓶告警 | bool/null | 需显式正常/异常码映射 |
| `low_voltage_battery.status` | 低压电瓶状态 | 枚举 | 由明确告警决定；只有电压仍unknown |
| `low_voltage_battery.source_fields` | 绑定来源 | 对象 | 用于追溯；不是原厂通用字段表 |
| `low_voltage_battery.reason` | 电瓶解析原因 | 字符串/null | unmapped 未绑定；explicit_mapping 已使用显式绑定 |

## 最容易误读的三组编码

| 字段 | 来源/处理阶段 | 已确认转换 |
|---|---|---|
| airState | 奇瑞通用摘要 | 0→on，1→off |
| airState | 智云规范层 | 0→off，1→on |
| doorLock | STSP转换前 | 1→已锁，2→解锁 |
| doorLock | STSP normalize_state转换后 | 0→已锁，1→解锁，其他→0xFFFF |
| trunkDoor | STSP转换前 | 1→打开，2→关闭 |
| trunkDoor | STSP转换后 | 1→打开，0→关闭，其他→0xFFFF |

本表解释的是读回状态，不是控制参数表。不要将开启命令中的1直接当作所有状态字段的“开启”。

## 显示建议

显示层优先使用已核实的规范字段；单位放在数值之外，未知显示“—”或“状态待确认”。动力电池电量与12V电瓶分开显示；未确认低压映射时不要显示假电量。快照应同时展示车辆上报时间；控制已受理不代表快照已经刷新。

胎压主码0–15、组合告警与平台差异详见 [胎压与电瓶状态](vehicle-health.md)；[能源字段](vehicle-energy.md)、[智云返回规范](zhiyun-responses.md)给出端侧调用方法。STSP batteryVoltage不能仅凭名字当成12V电瓶电压。

依据：`python/src/chery_vehicle_sdk/models.py`、`energy.py`、`stsp.py`、`zhiyun_responses.py`、`protocol/vehicle_health_spec.json`。门窗字段名同时参考当前小奇显示层；此处不将显示层特定枚举升级为所有车型的SDK保证。本次仅整理文档，没有联网查询或改动车况解析行为。
