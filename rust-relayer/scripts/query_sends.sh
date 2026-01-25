QUERY="send_packet.packet_src_port='transfer' AND send_packet.packet_src_channel='channel-0' AND tx.height>150"


curl --get "http://157.180.38.175:10266/tx_search" --data-urlencode "query=\"$QUERY\"" | jq > q.json