// 实现 raft.Storage 接口，为 etcd/raft 提供日志与状态持久化。
//
// 负责：
//   - 实现 InitialState()、Entries()、Term()、LastIndex()、FirstIndex()、Snapshot() 等接口方法
//   - 内部组合 WAL（追加日志）和 Snapshot（压缩旧日志）两个子模块
//   - 在内存中缓存最新的 unstable entries，减少磁盘 I/O
//   - 在应用快照后截断旧日志条目，释放存储空间

package storage
