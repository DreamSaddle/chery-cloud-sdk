# Consumer H5 每日签到协议

此节是协议说明，不是三语言SDK已实现的签到API。信息来自2026-11-09下载的公开生产H5脚本和一次本人授权账号的实测；不是签到奖励或多端登录长期兼容性的保证。

## 入口和配置

生产APK覆盖 `H5_OTHER_SERVICE=https://hybrid-sapp.chery.cn`；页面 `/package-mine/pages/sign-in/sign-in`。公开前端配置中的 `CHERY.DOMAIN=https://mobile-consumer-sapp.chery.cn` 是下表API基础地址。页面配置与服务端可能更新。

| 用途 | 方法和路径 | 参数 |
|---|---|---|
| 今日状态 | GET `/web/task/record/sign-in/daily` | `taskCode=SignUp01` |
| 提交签到事件 | POST `/web/event/trigger` | JSON `{"eventCode":"SJ10002"}` |
| 月历 | GET `/web/task/record/sign-in/month` | `taskCode=SignUp01&month=YYYY-MM` |
| 抽奖任务状态 | GET `/web/task/record/sign-in/lottery` | `taskCode=SignUpLottery03`，不是已证明的执行抽奖接口 |
| 奖励任务信息 | GET `/web/task/reward/info` | `taskCode=signMedal`或`signCoupon01` |

## 请求封装

普通App路径通过 `window.$flutter.fbToken()` → native `getToken`获取App consumer登录态，H5本地存储键为token。请求添加 `Authorization: Bearer <token>`，并把 `access_token`加入原始查询。

随后设置 `encryptFlag: true`，整个查询（包含taskCode/access_token）加密成为唯一的encryptParam参数；POST的JSON body也单独加密。加密是AES-256-CBC/PKCS7、每次随机16字节IV，`Base64(IV || ciphertext)`后只将`+`替换成`-`。固定参数来自公开客户端脚本，不是数字钥匙私钥。SDK自定义请求时需核对当前H5配置，不能把NTSP签名套在这里。

本次静态路径未看到单独HMAC/timestamp签名头；这不证明服务端没有其他检查。响应wrapper在HTTP200后按业务status解包，业务0/200返回data，401/601清理登录态并引导重新登录。

## 页面调用顺序

1. onLoad查询daily状态，要求continualDays为数字。
2. todayCompleted为false时提交一次SJ10002事件。
3. 等约1000ms，再查daily状态，更新页面；页面本身可能自动签到，不能把运行该H5当成只读操作。
4. 再加载月历及奖励任务数据。

所选前端在提交后只校验continualDays类型，并未再次明确断言todayCompleted=true。因此独立封装应以复查完成状态为证，而不是只看POST200；请求超时后先读状态，不能盲目重发。

历史一次授权实测：操作前todayCompleted=false、continualDays=0，单次POST后复查true、1。未验证具体奖励到账数量，也未设置定时签到。另一处旧Vuex `USER + SJ50001` 路径不是本页当前事件，不要混用。
