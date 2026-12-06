# 云端协议

## 1. App / BFF 登录态

`protocol_defaults.json` 给出基线地址、版本及固定客户端参数。基础地址可通过 Config 替换，SDK要求 HTTPS。下面的路径均相对于对应基础地址。

1. `POST /api/v1/common/secret`，传入 `algorithm=aes` 和账号名，获取本次密码加密的 `random`、`iv`。
2. 密码层：`Base64(AES-CBC-PKCS7(password + "|" + random, random, iv))`。这是密码层，外面仍有 App 请求封装。
3. `POST /api/v1/uaa/mobile/token/secret/app`，提交加密密码及客户端设备描述，成功返回 App access/refresh token。
4. `POST /api/v1/uaa/oauth/refresh-token` 用于已有 refresh token 换新登录态；真实过期账号的刷新兼容性未全面验证。

App 请求查询字符串按源码构造后加密为 `encryptParam`；body为紧凑JSON再加密。封装为随机16字节IV、AES-CBC/PKCS7、`Base64(IV || ciphertext)`，把 `+` 替换成 `-`。具体 key长度与固定参数见 Config；不要把密码层的临时参数当成 App 固定封装参数。

## 2. 车辆列表与 SDK 登录态

- `GET /web/chery/car-service/v2/car-manage/list?mergeAuthFlag=1` 获取本人/授权车辆列表。
- `POST /web/chery/car-service/v2/car-appsdk/getTspSdkToken` 获取车辆侧 SDK token 和用户字段。
- 本仓库按车辆列表分流 NTSP platform0、DTSP platform1（[DTSP 合约](dtsp.md)）及[STSP platform2车况、权限与基础控制](stsp.md)。STSP仅开放锁车及空调开关。不要因为返回了某种 token 就切换协议或使用银基数字钥匙接口。

App accessToken 和 NTSP sdk_token 分别保存。Consumer H5 的 Bearer token、数字钥匙 SDK Authorization 也不能按名字相似就互换。

## 3. NTSP 签名

原生请求使用SDK token、userId、随机nonce、timestamp、x-App-Id及sign。Authorization使用该NTSP token原值，不能任意添加Bearer前缀。

签名输入与实现一致：

```text
canonical_body(body) + secretKey=<client shared constant>&nonce=<nonce>&timestamp=<timestamp>&x-App-Id=<brand>
sign = UPPERCASE(Base64(HMAC-SHA256(secret, UTF8(input))))
```

`canonical_body`按键排序递归处理对象，键值间使用 `=`、字段后保留 `&`。数组沿用已恢复的客户端拼接规则，不是常规URL查询、标准JSON排序或通用JSON canonicalization；以三语言实现和固定测试向量为准。嵌套数组等未支持形状应拒绝。

## 4. 车况和车控

车况与能力入口见各语言 `state`、`permissions` 和只读白名单。云端快照需检查服务端数据时间。

常见控制路径 `/asc/v1/vc/lockControl`、`engineControl`、`windowControl` 等。锁车 `lockType="0"`；启动发动机 `controlType="1"` 且必须提供正整数分钟 `times`；车窗关闭/开启/通风 `controlType="0"/"1"/"2"`。这是观察到的规则子集，不是所有车型的完整参数规范。

控制提交不重试；`A00079`为受理，不是车辆已执行。Ticket保留VIN、action、seq；只查询原Ticket回执，匹配VIN/seq、区分中间态与最终成功/失败。不要用请求写入完成、HTTP200或历史engineState来推断实车动作已经成功。

所有控制必须来自调用方显式操作；测试与示例不自动执行控制。

短信验证码发送与登录的独立路径、请求字段及滑块参数见 [验证码登录](sms-login.md)。
