# go-regional

Go 1.26 公共库，模块路径为 `github.com/betacats/go-regional`。根包名为 `regional`。
请求入口选择展示语言，门店提供时区和币种。业务代码显式使用日期、金额和翻译函数。

## 在服务中使用

下面的示例假定已通过认证并加载了单店配置。日期按门店时区查询，切换界面语言不改变查询范围或金额。

```go
region := regional.FromContext(ctx)
start, end, err := calendar.DayRangeUTC("2026-12-13", region.Timezone)
if err != nil {
    return err
}
// 查询条件为 created_at >= start AND created_at < end
amount := format.Money(decimal.NewFromInt(1050), region.Currency) // SGD 显示 S$10.50
title := i18n.Text(region.Locale, labels["report.total"], "合计")
```

## 接入顺序

1. 在认证之后挂载 `transport/http` 的 `regionalhttp.Middleware`。回调读取可信门店配置，只有请求头没有可用语言时才需要查询员工偏好。运营后台如需固定中文，可直接调用 `regional.WithContext` 设置 `Locale`。
2. 在内部一元 RPC 服务端挂载 `regionalgrpc.UnaryServerInterceptor`。服务端只恢复随请求传来的属性，未携带语言时保留原文。
3. 启用客户端拦截器前，检查需要原文的写入、校验、历史快照以及跨店调用。原文调用使用 `regionalgrpc.WithoutLanguage(ctx)`。仅删除 outgoing Metadata 的 `lang` 会被拦截器重新补上。
4. 在已核对的客户端挂载 `regionalgrpc.UnaryClientInterceptor`。普通展示调用直接使用原有 ctx。医院、门店编号和权限校验仍由业务服务管理。跨店请求由调用方明确提供目标门店环境。

```go
// 示例中的 shop 来自已认证的门店配置。employeeLocale 由接入服务实现。
middleware := regionalhttp.Middleware(func(r *http.Request, requestLocale string) regionalhttp.Settings {
    s := regionalhttp.Settings{
        ShopLocale: shop.DefaultLocale,
        Timezone:   shop.Location,
        Currency:   shop.Currency,
    }
    if requestLocale == "" {
        s.EmployeeLocale = employeeLocale(r.Context())
    }
    return s
})
```

完整的 HTTP → gRPC 示例见 [region_test.go](region_test.go)。公共库不查询数据库，不依赖 go-zero、ORM 或 Excel。

## 约定

| 模块 | 调用约定 |
| --- | --- |
| `locale` | 请求头按权重解析，再依次使用员工偏好、门店默认语言、英语。标准码为 en、zh-Hans、zh-Hant、ja、ko。 |
| `i18n` | 系统文案按目标语言、英语、原文回退。资源与模板由业务服务维护。保留员工自定义内容和历史快照。 |
| `calendar` | 使用非空的门店 IANA 时区，日期区间为 UTC 左闭右开。生日等纯日期保留日历值。 |
| `money` | 内部金额固定为主单位的 1/100。SGD 的结算步长为 1，JPY 为 100。整数存储值无法表达 0.001 主单位。换算不舍入，分摊与尾差由订单业务决定。 |
| `format` | 金额按币种精度展示，可加符号前缀。时间点由调用方指定布局。页面的区域排版、千分位和 Excel 样式由各展示端处理。 |

`regional.FromContext` 未注入时返回零值。无门店请求可以只设置语言。门店日期和金额计算前，由接入方保证配置完整。结算以可信门店或订单数据为准。

一元 RPC 沿用 `lang`、`shop-timezone`、`currency-code`、`currency-symbol`、`currency-minor-units`，增加 `shop-locale` 表示门店默认语言。符号按 URL 路径段转义。显式传递的币种信息整体优先，覆盖时请提供完整三项。原文模式只清除展示语言，保留门店默认语言。

## 金额结算

三个结算方法的输入为 `decimal.Decimal`，输出为 `(int64, error)`，两端均使用固定 1/100 刻度。主单位输入先用 `money.Centi` 转换一次，已有内部金额直接传入。使用原始十进制字符串或整数构造金额，经过 `float64` 丢失的精度无法恢复。

| 入口 | 用途 | SGD 12.345 输入 1234.5 | JPY 12.50 输入 1250 |
| --- | --- | --- | --- |
| `ExactSettlement` | 校验收款、充值、退款等提交值 | 拒绝 | 拒绝 |
| `RoundSettlement` | 计算结果四舍五入，恰好一半时远离零 | 1235 | 1300 |
| `TruncateSettlement` | 仅在明确要求时向零截断 | 1234 | 1200 |

例如 `-12.345` SGD 的内部金额为 `-1234.5`，四舍五入得到 `-1235`，截断得到 `-1234`。已有整数可用 `ValidSettlementAmount` 校验。

- 支持 0、1、2 位小数，结算步长分别为 100、10、1。代码缺失或精度不支持时，结算方法返回 `ErrUnsupportedCurrency`，`SettlementStep()` 返回 0，禁止用作除数。
- 提交值不符合步长时，严格校验返回 `ErrInvalidPrecision`。结算结果超过 int64 范围时返回 `ErrAmountOverflow`。调用方应处理错误，不能把失败当作零金额。
- 正负号、额度和合计由业务层校验。折扣、拆零和成本计算保留中间精度，避免逐步舍入。分摊明细合计应等于实付，退款累计不得超过原实付，全退时结清剩余金额。展示字符串不参与记账。

## 本地验证

```sh
go test -race ./...
go vet ./...
```
