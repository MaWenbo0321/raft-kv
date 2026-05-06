// 基于内存 map 的 KV 状态机（Finite State Machine）。
//
// 负责：
//   - 维护 map[string]string 作为实际存储
//   - 实现 Apply(cmd Command) 方法，执行 put / delete 操作并更新 map
//   - 实现 Get(key) 方法，供读请求直接查询当前状态
//   - 提供加锁保护，允许 ready_loop 与 HTTP handler 并发访问

package fsm
