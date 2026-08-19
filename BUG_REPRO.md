Bug: 重放成功后旧状态又盖回来了

How to trigger: 先失败后重放成功，再等旧回写到达

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
