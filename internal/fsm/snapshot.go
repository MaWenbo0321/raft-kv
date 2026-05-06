// FSM 状态的快照序列化与反序列化。
//
// 负责：
//   - 将 kv.go 中的内存 map 序列化为字节流（JSON / protobuf / gob）
//   - 将字节流反序列化并恢复到 KV 状态机，用于安装快照
//   - 由 ready_loop 在触发快照时调用，生成的字节流写入 storage/snapshot.go

package fsm
