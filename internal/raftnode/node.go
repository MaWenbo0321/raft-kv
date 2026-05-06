// Raft 节点的核心结构与生命周期管理。
//
// 负责：
//   - 持有 etcd/raft 的 Node 实例、Storage、FSM、Transport 的引用
//   - 提供 Start / Stop 方法，启动/停止 ready_loop 与 tick 定时器
//   - 在启动时区分"新建集群"与"从已有数据重启"两种路径
//   - 暴露 Propose、ReadIndex、TransferLeadership 等对外接口

package raftnode
