PORT_ID=transfer
CHAN_ID=channel-0
SEQ=60011
KEY_ASCII="acks/ports/transfer/channels/channel-0/sequences/8"
#KEY_ASCII="nextConnectionSequence"
KEY_HEX=$(printf '%s' "$KEY_ASCII" | xxd -p | tr -d '\n')

# optional: set a height
HEIGHT=0   # 0 = latest

curl "http://46.62.214.255:12266/abci_query?path=%22store/ibc/key%22&data=0x$KEY_HEX&prove=true&height=35553"
#curl "http://157.180.38.175:10266/abci_query?path=%22store/ibc/key%22&data=0x$KEY_HEX&prove=true"
