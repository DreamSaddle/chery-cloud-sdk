# 座椅加热与通风（未实车验证）

现有 `SubmitUnverified(ctx, vin, "seat", params, true)` 会依据车辆平台选择适配器。发送不代表执行成功，应继续使用原有票据与匹配回执查询；所有提交均不会自动重发。

```go
ticket, err := client.SubmitUnverified(ctx, vin, "seat", map[string]any{
    "mSeatHeating": "2", // 主驾加热；"0" 表示关闭
}, true)
```

至少需要一项实际座椅字段。前两排档位为规范整数值 0..3，NTSP 第三排字段为 0..4；公共 catalog 的座椅档位参数仍使用字符串，times 为正整数。档位不代表车型实际具备对应硬件，权限及车端回执仍决定是否支持。

- NTSP（platform 0）：继续使用原 seatControl，字段原样发送。可选 times 沿用原协议；不得仅传时长。
- DTSP（platform 1）：独立 seat 动作发送到原 airState 端点，仅发送已有座椅字段和可选 times→airTime。不会加入 airState 或 airType，也不会自动开启空调。支持 m/p/bl/br/bmSeatHeating 与 m/p/bl/br/bmSeatAiry，分别对应主驾、副驾、后排左/右/中；第三排等未映射意图会拒绝。
- STSP（platform 2）：加热使用 SEAT_HEATING，支持 m/p/bl/bm/brSeatHeating→LEFTHEAT/RIGHTHEAT/BACKLEFTHEAT/BACKMIDDLEHEAT/BACKRIGHTHEAT。部分关闭的 extCmd value 将 0 转为 8，其他档位保持原值。仅当五项加热全部明确为 0，才发送父 value=2 且省略 extCmd；其他情况发送父 value=1 加相应 extCmd。
- STSP 通风使用 SEAT_VEN，仅支持 mSeatAiry/pSeatAiry→LEFTBLOW/RIGHTBLOW；父 value 始终为 1，关闭档位用 extCmd value=8，即使前排两项均关闭也保留两条 extCmd。后排通风、第三排、times 均没有已确认映射，直接拒绝；同一请求同时含加热和通风也拒绝，不会静默丢弃其中一种意图或自动拆成多次车控。

上述新增适配经离线映射及模拟 HTTP 验证，尚无本轮实车动作确认。
