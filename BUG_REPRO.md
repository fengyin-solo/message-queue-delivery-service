Bug: 取消一条投递租约后，下一条正常请求会串到旧状态里

How to trigger: 先让第一条请求取消，再立刻发第二条请求

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
