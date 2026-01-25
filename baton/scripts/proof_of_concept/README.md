# Proof of Concept

End-to-end demo of multi-hop validation and message splitting with Baton modules.

This is intended to demonstrate Baton from start to finish. This demo validates two multi-hop channels by simulating governance/dao voting, and uses those two channels to validate a third channel. A transfer message originating on baton-0 can then be split along channel-0 and channel-1. 

## Initialization

Please refer to the README located in */scripts/*.

## Commands

The main commands for running the demo are provided in order in *poc_demo.sh*.

## Splitting the transfer message

After ensuring that each of the three channels are validated:

1. Enter into container chain0's (baton-0's) bash.
2. Use *batond* to generate an ibc-transfer tx using the --generate-only and --packet-timeout-height 0-0 flags.
3. Copy the transaction's json data. This is the first element of the "messages" array.
4. Call

```bash
batond tx splitter split <tx data> baton-2 channel-0 channel-1 --from alice --gas auto
```

This will send the transfer tx to baton-2 along channels channel-0 and channel-1.

5. Enter into container chain2's (baton-2's) bash.
6. Check that the transfer has been received by querying bank balances.

```bash
batond query bank balances...
```
