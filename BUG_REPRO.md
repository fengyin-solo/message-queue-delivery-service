Bug: 发布成功事件和真正提交不同步

How to trigger: 先触发一次失败，再重试到成功

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
