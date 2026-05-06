// Write-Ahead Log（预写日志）的读写封装。
//
// 负责：
//   - 将 HardState 和 []Entry 追加写入磁盘文件，保证 crash-safe
//   - 节点重启时从 WAL 文件恢复未持久化的日志条目
//   - 实现日志段滚动（segment rotation）与旧段清理
//   - （简化实现可直接包装 etcd/wal 或仅做顺序追加文件）

package storage
