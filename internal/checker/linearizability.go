// 线性一致性（Linearizability）验证器。
//
// 负责：
//   - 记录每个客户端请求的调用时间、返回时间和操作结果，构成操作历史
//   - 使用 Wing & Gong 算法（或 porcupine 库）检验操作历史是否满足线性一致性
//   - 在混沌测试结束后输出验证报告：PASS 或标出第一个违例点
//   - 为 kv.go 定义顺序规格（sequential specification），作为验证的参考模型

package checker
