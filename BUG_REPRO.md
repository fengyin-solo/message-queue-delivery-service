Bug: 批量导出时，A 批会混进 B 批内容

How to trigger: 先导出 A，再提交 B，再回头看 A

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
