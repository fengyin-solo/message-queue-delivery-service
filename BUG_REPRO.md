Bug: 请求超时返回后，后台调度还在继续

How to trigger: 先让请求超时，再关服务看残留

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
