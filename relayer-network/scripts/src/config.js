const { configDotenv } = require("dotenv");
const path = require("path");

const env_path = path.resolve(path.dirname(__filename), "../.env");
configDotenv({path: env_path});

const ALICE_KEYS = process.env.ALICE_KEYS;
const RN_CORE = process.env.RN_CORE;
const RN_CORE_CODE = process.env.RN_CORE_CODE;
const RPC_ADDR = process.env.RPC_ADDR;

module.exports = {
    ALICE_KEYS,
    RN_CORE,
    RN_CORE_CODE,
    RPC_ADDR
}