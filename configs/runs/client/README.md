# 客户端回归

- [integration](integration.yaml) 顺序验证已有挂载、缓存、三端一致性和子目录。默认 16-tikv，可用 `--target` 指定其他环境。缺少资源时按整批记录缺口。
- [baseline](baseline.yaml) 独立验证可见性、数据完整性、写回恢复和分层缓存。
- [supplement](supplement.yaml) 引用 baseline，自动扣除 [regular](../regular.yaml) 已选场景。当前 15 项中已有 11 项，补测 4 项。补测不会执行 regular。

修改覆盖范围只需维护 baseline 和源 Suite。使用相同构建及环境的日常结果时才合并补测结论。

```bash
./bin/dingofs-test-runner plan --dry-run --run-file configs/runs/client/supplement.yaml \
  --environment configs/environments/40-dingofs.yaml --summary
```
