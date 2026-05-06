// Raft 快照的持久化与加载。
//
// 负责：
//   - 将 raftpb.Snapshot（含元数据 + FSM 状态字节）写入磁盘
//   - 节点重启或安装来自 Leader 的快照时，从磁盘读取并校验完整性
//   - 维护最多保留 N 个历史快照文件，自动清理过旧快照

package storage
