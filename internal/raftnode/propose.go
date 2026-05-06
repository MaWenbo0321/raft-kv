// 向 Raft 日志提交写请求（Propose）的逻辑。
//
// 负责：
//   - 将上层命令序列化为字节流，调用 node.Propose
//   - 为每个 Proposal 分配唯一 ID，注册回调 channel 等待提交确认
//   - 实现超时控制，超时后向调用方返回错误
//   - 在 ready_loop 应用条目时，通过 ID 找到对应 channel 并回写结果

package raftnode
