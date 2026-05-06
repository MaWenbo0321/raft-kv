// Raft Ready 处理主循环。
//
// 负责：
//   - 在独立 goroutine 中持续从 node.Ready() channel 接收就绪批次
//   - 按顺序执行：持久化 HardState + Entries → 发送消息给 Peer → 应用快照 → 应用已提交条目到 FSM
//   - 调用 node.Advance() 通知 raft 库继续推进
//   - 处理 ticker，定期调用 node.Tick() 驱动选举与心跳超时

package raftnode
