// 故障注入工具，用于测试集群在异常场景下的正确性。
//
// 负责：
//   - 实现可控的网络分区：隔离指定节点组，模拟脑裂
//   - 模拟消息丢失、延迟、乱序，验证 Raft 协议容错能力
//   - 提供 Kill(nodeID) / Restart(nodeID) 接口，模拟节点崩溃与重启
//   - 配合 checker/linearizability.go 验证操作历史的正确性

package cluster
