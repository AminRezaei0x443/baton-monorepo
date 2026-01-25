ignite scaffold module ccci --ibc
ignite scaffold list invocation sender target fund_id fund_amount data_body --no-message --module ccci
ignite scaffold list sentInvocation invocationId chain sender --no-message --module ccci
ignite scaffold list timedoutInvocation sender target data_body fund_id fund_amount --no-message --module ccci
ignite scaffold packet ibcInvocation target fund_id fund_amount data_body --ack invocationId --module ccci
