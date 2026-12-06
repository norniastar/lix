# 变更日志

本项目的所有重要变更都会记录在此文件中。

格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，
版本遵循[语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

## [1.1.0] - 2026-12-06

### 新增

- `Seq.TakeWhile`、`Seq2.TakeWhile`：惰性返回 predicate 首次拒绝之前的元素，拒绝后立即停止上游迭代。
- `Seq.DropWhile`、`Seq2.DropWhile`：惰性跳过 predicate 首次拒绝之前的元素；拒绝后不再调用 predicate。
- `Chunk`：惰性地将 `Seq` 按固定大小切分为新分配的切片；`size` 小于 1 时在构造时 panic，
  与 `slices.Chunk` 一致。返回 `Seq[[]V]` 的方法会导致方法集无限实例化，因此使用顶层函数。
- `Seq.Concat`、`Seq2.Concat`：惰性地依次连接多个序列。

### 变更

- **最低 Go 版本提升至 1.27.4**（原为 1.27.0）。

### 测试

- 新增上述操作的惰性、停止传播、可重复遍历契约测试，以及与切片模型、`slices.Chunk` 对照的 Fuzz。

## [1.0.1] - 2026-10-24

### 撤回

- 撤回 `v1.0.0`：`Seq2.Map` 已重命名为 `Seq2.MapValues`。`v1.0.0` 尚未投入使用，
  因此以撤回加补丁版本的方式发布，而不升级主版本。

### 变更

- **破坏性**：`Seq2.Map` 重命名为 `Seq2.MapValues`，与 `Seq2.MapKeys` 和 `lo.MapValues` 的命名保持一致；
  签名与行为不变，调用方只需替换方法名。
- `GroupBy`、`GroupPairsBy` 改用“键到位置”的索引加有序分组切片，每个元素只需一次 map 查找。
  键大量重复时更快（基准：16 个分组快 18%–26%，365 个分组快 5%–13%）；
  键几乎全部唯一时耗时不变，内存增加约 29%。签名与行为不变。
- `SortBy`、`SortByDescending` 的 `Seq` 与 `Seq2` 实现合并为共享的稳定排序帮助函数；
  `Reverse` 改用 `slices.Backward`，`Collect` 改用 `slices.AppendSeq` 与 `maps.Collect`。
  行为与性能不变。

### 文档

- README 边界说明补充负数 `Take`/`Drop`、空序列 `Collect`、零值序列和 `Seq2` 键约束的语义。

### 测试

- 新增全部中间操作的构造期惰性契约测试，以及带状态派生序列的可重复遍历契约测试。
- 新增 `Collect`、`SortBy`、`Reverse`、`UniqBy`、`GroupBy`、`GroupPairsBy` 基准与手写循环基线，
  覆盖 `Seq`、`Seq2` 和升降序变体。
- 新增 `GroupPairsBy` 按首次出现顺序分组的确定性测试。
- 新增覆盖完整 `int` 范围的 `RangeWithSteps` Fuzz，以及 `Seq`/`Seq2` 升降序排序稳定性 Fuzz。

## [1.0.0] - 2026-08-22

### 新增

- 基于标准库 `iter` 的 `Seq`、`Seq2` 和 `Pair` 类型。
- 覆盖映射、展开、筛选、去重、窗口、排序、分组、归约、检索和物化的完整操作集。
- `Enumerate`、`KeyBy` 和 `Associate` 等类型安全键转换能力。
- `Drop`、`UniqBy`、`SomeBy`、`EveryBy` 和 `Length` 等与 `lo/it` 一致的操作名称。
- 切片、map、标准迭代器、Pair 切片、可变参数和整数区间数据源。
- `Seq` 与 `Seq2` 对称的查询、短路和遍历操作。
- 可执行示例、行为测试、基准测试和 CI。
- 为全部公开函数和方法提供由 `go test` 验证的 Go Example。
- 停止传播、短路、空序列、计数边界和重复键契约测试。
- `RangeWithSteps`、窗口、反转、去重、Pair 往返、稳定排序和分组性质的 Fuzz 测试。
- 固定版本的本地变异测试与 CRAP 报告脚本。

[Unreleased]: https://github.com/norniastar/lix/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/norniastar/lix/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/norniastar/lix/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/norniastar/lix/releases/tag/v1.0.0
