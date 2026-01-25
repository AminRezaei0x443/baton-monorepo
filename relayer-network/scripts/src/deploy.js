const { SigningCosmWasmClient } = require("@cosmjs/cosmwasm-stargate");
const { coins } = require("@cosmjs/amino");
const { DirectSecp256k1HdWallet } = require("@cosmjs/proto-signing");
const { GasPrice } = require("@cosmjs/stargate");
const {ALICE_KEYS, RPC_ADDR, RN_CORE_CODE} = require("./config");
const fs = require("fs");


const main = async () => {
    const feeDenomination = "stake";
    const gasPrice = GasPrice.fromString(`1${feeDenomination}`);

    try {
        const wallet = await DirectSecp256k1HdWallet.fromMnemonic(ALICE_KEYS, { prefix: "cosmos" });
        const [account] = await wallet.getAccounts();

        console.log(`Wallet Address: ${account.address}`);

        const client = await SigningCosmWasmClient.connectWithSigner(RPC_ADDR, wallet, { gasPrice });
        console.log("Connected to the blockchain.");
        
        const coreCode = fs.readFileSync(RN_CORE_CODE);
        console.log('Uploading WASM contract...');                                                                                                                                                                                        

        const uploadResult = await client.upload(account.address, coreCode, "auto");                                                                                                                                                   
        console.log('Contract uploaded. Code ID:', uploadResult.codeId);  

        const initMessage = {

        };

        const instantiateResult = await client.instantiate(
            account.address,
            uploadResult.codeId,
            initMessage,
            "RN-Core Contract",
            "auto"
        );

        console.log('Contract instantiated. Address:', instantiateResult.contractAddress); 
    } catch (error) {
        console.error("An error occurred during the execution:", error);
        process.exit(1);
    }
};

main();