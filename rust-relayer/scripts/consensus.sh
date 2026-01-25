KEY_ASCII="clients/07-tendermint-1/consensusStates/0-25199"
#KEY_ASCII="nextConnectionSequence"
KEY_HEX=$(printf '%s' "$KEY_ASCII" | xxd -p | tr -d '\n')

# optional: set a height
HEIGHT=0   # 0 = latest

curl "http://46.62.214.255:11266/abci_query?path=%22store/ibc/key%22&data=0x$KEY_HEX&prove=true&height=25200"
#curl "http://157.180.38.175:10266/abci_query?path=%22store/ibc/key%22&data=0x$KEY_HEX&prove=true"
