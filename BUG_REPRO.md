Bug: 统计快照会被后续写入改掉

How to trigger: 先提交一批，再并发刷新统计和写入

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
