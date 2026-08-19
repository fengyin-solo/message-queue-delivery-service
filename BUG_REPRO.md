Bug: 回滚和审计把前一次结果盖掉了

How to trigger: 先触发错误回滚，再重试一次成功

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
