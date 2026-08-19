Bug: 业务拒绝和临时失败在重试链路里被混成一类

How to trigger: 先触发拒绝，再触发一次可重试失败

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
