# openshortcli

`openshortcli` 是 `openshort` 的独立 Go 业务客户端，基于 Ignite `cosmosclient` 实现。

主文档请优先查看：

- [openshort/readme.md](/Users/guyuxiang/Documents/golang/cosmos/openshort/readme.md)

## 构建

```bash
cd /Users/guyuxiang/Documents/golang/cosmos/openshortcli
go build .
```

## 默认配置

- node: `http://127.0.0.1:26657`
- home: `/Users/guyuxiang/.openshort`
- prefix: `cosmos`
- keyring backend: `test`

## 示例

```bash
./openshortcli account address alice
./openshortcli query link abc123
./openshortcli query stats
./openshortcli tx buy-short-url auto 100stake 6 --from alice
./openshortcli tx set-long-url abc123 https://example.com --from alice
./openshortcli tx set-sell abc123 true --from alice
./openshortcli tx set-price abc123 200stake --from alice
./openshortcli tx renew abc123 2592000 --from bob
./openshortcli tx buy-short-url-escrow abc123 200stake --from bob
./openshortcli tx confirm-escrow abc123 --from alice
./openshortcli tx add-blacklist evil.com true --from alice
```

## 说明

- `buy-short-url auto ...` 中的 `auto` 表示请求链上自动生成短链
- `--generate-only` 可以只生成交易而不广播
- `openshortd` 已不再暴露 `sas` 业务命令
