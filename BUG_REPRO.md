Bug: 坏消息进死信后，后续同 key 读取会崩

How to trigger: 先走一次坏消息，再读取同一个 key

Error: saved packet changed after the next request / canceled dispatch still called downstream / business rejection was retried as a side effect / older attempt overwrote final state
