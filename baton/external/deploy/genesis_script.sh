# IMPORTANT: This file is used to configure genesis files in large scale deployments
# DO NOT DELETE

export TMP_GENESIS="/root/.baton/config/tmp_genesis.json"
export GENESIS="/root/.baton/config/genesis.json"
export STAKING_TOKEN=stake

jq ".app_state[\"staking\"][\"params\"][\"bond_denom\"]=\"${STAKING_TOKEN}\"" "$GENESIS" >"$TMP_GENESIS" && mv "$TMP_GENESIS" "$GENESIS"
jq ".app_state[\"crisis\"][\"constant_fee\"][\"denom\"]=\"${STAKING_TOKEN}\"" "$GENESIS" >"$TMP_GENESIS" && mv "$TMP_GENESIS" "$GENESIS"
jq ".app_state[\"gov\"][\"deposit_params\"][\"min_deposit\"][0][\"denom\"]=\"${STAKING_TOKEN}\"" "$GENESIS" >"$TMP_GENESIS" && mv "$TMP_GENESIS" "$GENESIS"
jq ".app_state[\"evm\"][\"params\"][\"evm_denom\"]=\"${STAKING_TOKEN}\"" "$GENESIS" >"$TMP_GENESIS" && mv "$TMP_GENESIS" "$GENESIS"
jq ".app_state[\"inflation\"][\"params\"][\"mint_denom\"]=\"${STAKING_TOKEN}\"" "$GENESIS" >"$TMP_GENESIS" && mv "$TMP_GENESIS" "$GENESIS"
jq ".app_state[\"consensus_params\"][\"block\"][\"max_bytes\"]=\"44040192\"" "$GENESIS" >"$TMP_GENESIS" && mv "$TMP_GENESIS" "$GENESIS"
jq ".app_state[\"consensus_params\"][\"evidence\"][\"max_bytes\"]=\"2097152\"" "$GENESIS" >"$TMP_GENESIS" && mv "$TMP_GENESIS" "$GENESIS"

# CLIENT.TOML
sed -i 's/localhost/0.0.0.0/g' /root/.baton/config/client.toml
sed -i 's/keyring-backend = "os"/keyring-backend = "test"/g' /root/.baton/config/client.toml

# CONFIG.TOML
sed -i 's/127\.0\.0\.1:26657/0\.0\.0\.0:26657/g' /root/.baton/config/config.toml
sed -i 's/cors_allowed_origins = \[\]/cors_allowed_origins = \[\"\*\", \]/g' /root/.baton/config/config.toml
sed -i 's/timeout_propose = "3s"/timeout_propose = "1s"/g' /root/.baton/config/config.toml # block speed
sed -i 's/timeout_commit = "5s"/timeout_commit = "1s"/g' /root/.baton/config/config.toml # block speed
sed -i 's/size = 5000"/size = 50000"/g' /root/.baton/config/config.toml # vvv mempool vvv
sed -i 's/max_txs_bytes = 1073741824/max_txs_bytes = 2147483648/g' /root/.baton/config/config.toml
sed -i 's/cache_size = 10000/cache_size = 100000/g' /root/.baton/config/config.toml
sed -i 's/max_tx_bytes = 1048576/max_tx_bytes = 2097152/g' /root/.baton/config/config.toml