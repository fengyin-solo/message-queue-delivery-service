Bug: 批量导入订阅者后，前一批内容被后一批污染

How to trigger: 先导入第一批，再导入第二批，然后回查第一批

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
