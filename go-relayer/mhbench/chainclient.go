package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	rpchttp "github.com/cometbft/cometbft/rpc/client/http"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/crypto/hd"
	"github.com/cosmos/cosmos-sdk/crypto/keyring"
	"github.com/cosmos/cosmos-sdk/std"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtx "github.com/cosmos/cosmos-sdk/x/auth/tx"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/go-bip39"
	ibctransfertypes "github.com/cosmos/ibc-go/v7/modules/apps/transfer/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type encodingConfig struct {
	InterfaceRegistry codectypes.InterfaceRegistry
	Marshaler         codec.Codec
	TxConfig          client.TxConfig
	Amino             *codec.LegacyAmino
}

func newEncodingConfig() encodingConfig {
	interfaceRegistry := codectypes.NewInterfaceRegistry()
	amino := codec.NewLegacyAmino()
	marshaler := codec.NewProtoCodec(interfaceRegistry)
	txConfig := authtx.NewTxConfig(marshaler, authtx.DefaultSignModes)

	std.RegisterLegacyAminoCodec(amino)
	std.RegisterInterfaces(interfaceRegistry)
	authtypes.RegisterInterfaces(interfaceRegistry)
	banktypes.RegisterInterfaces(interfaceRegistry)
	ibctransfertypes.RegisterInterfaces(interfaceRegistry)
	channeltypes.RegisterInterfaces(interfaceRegistry)

	return encodingConfig{
		InterfaceRegistry: interfaceRegistry,
		Marshaler:         marshaler,
		TxConfig:          txConfig,
		Amino:             amino,
	}
}

type ChainClient struct {
	ChainID       string
	RPCAddr       string
	GRPCAddr      string
	AccountPrefix string
	Denom         string
	GasLimit      uint64
	GasAdjustment float64
	GasPrices     string

	encoding  encodingConfig
	rpc       *rpchttp.HTTP
	grpcConn  *grpc.ClientConn
	clientCtx client.Context

	authQuery    authtypes.QueryClient
	channelQuery channeltypes.QueryClient
}

func NewChainClient(ctx context.Context, chainID, rpcAddr, grpcAddr, prefix, denom, gasPrices string, gasAdjustment float64, gasLimit uint64) (*ChainClient, error) {
	if strings.TrimSpace(rpcAddr) == "" {
		return nil, fmt.Errorf("rpc address required for chain %s", chainID)
	}
	if strings.TrimSpace(grpcAddr) == "" {
		return nil, fmt.Errorf("grpc address required for chain %s", chainID)
	}

	rpcClient, err := rpchttp.New(rpcAddr, "/websocket")
	if err != nil {
		return nil, fmt.Errorf("rpc client: %w", err)
	}

	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(dialCtx, grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}

	encoding := newEncodingConfig()

	setBech32Prefixes(prefix)

	clientCtx := client.Context{}.
		WithChainID(chainID).
		WithCodec(encoding.Marshaler).
		WithInterfaceRegistry(encoding.InterfaceRegistry).
		WithTxConfig(encoding.TxConfig).
		WithLegacyAmino(encoding.Amino).
		WithClient(rpcClient).
		WithNodeURI(rpcAddr).
		WithBroadcastMode("block").
		WithGRPCClient(conn).
		WithAccountRetriever(authtypes.AccountRetriever{})

	cc := &ChainClient{
		ChainID:       chainID,
		RPCAddr:       rpcAddr,
		GRPCAddr:      grpcAddr,
		AccountPrefix: prefix,
		Denom:         denom,
		GasLimit:      gasLimit,
		GasAdjustment: gasAdjustment,
		GasPrices:     gasPrices,
		encoding:      encoding,
		rpc:           rpcClient,
		grpcConn:      conn,
		clientCtx:     clientCtx,
		authQuery:     authtypes.NewQueryClient(conn),
		channelQuery:  channeltypes.NewQueryClient(conn),
	}
	return cc, nil
}

func (cc *ChainClient) Close() {
	if cc.grpcConn != nil {
		_ = cc.grpcConn.Close()
	}
}

type AccountSigner struct {
	Name          string
	Keyring       keyring.Keyring
	Mnemonic      string
	Address       sdk.AccAddress
	AccountNumber uint64
	Sequence      uint64
	mu            sync.Mutex
}

func NewAccountFromMnemonic(name, mnemonic, prefix string) (*AccountSigner, error) {
	if strings.TrimSpace(mnemonic) == "" {
		return nil, fmt.Errorf("mnemonic required for account %s", name)
	}
	setBech32Prefixes(prefix)
	kr := keyring.NewInMemory(codec.NewProtoCodec(codectypes.NewInterfaceRegistry()))
	info, err := kr.NewAccount(name, mnemonic, "", hd.CreateHDPath(118, 0, 0).String(), hd.Secp256k1)
	if err != nil {
		return nil, err
	}
	addr, err := info.GetAddress()
	if err != nil {
		return nil, err
	}
	return &AccountSigner{
		Name:     name,
		Keyring:  kr,
		Mnemonic: mnemonic,
		Address:  addr,
	}, nil
}

func NewRandomAccount(name, prefix string) (*AccountSigner, error) {
	entropy, err := bip39.NewEntropy(256)
	if err != nil {
		return nil, err
	}
	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return nil, err
	}
	return NewAccountFromMnemonic(name, mnemonic, prefix)
}

func setBech32Prefixes(prefix string) {
	if strings.TrimSpace(prefix) == "" {
		return
	}
	cfg := sdk.GetConfig()
	cfg.SetBech32PrefixForAccount(prefix, prefix+"pub")
	cfg.SetBech32PrefixForValidator(prefix+"valoper", prefix+"valoperpub")
	cfg.SetBech32PrefixForConsensusNode(prefix+"valcons", prefix+"valconspub")
}

func (cc *ChainClient) queryAccount(ctx context.Context, addr sdk.AccAddress) (authtypes.AccountI, error) {
	res, err := cc.authQuery.Account(ctx, &authtypes.QueryAccountRequest{Address: addr.String()})
	if err != nil {
		return nil, err
	}
	var account authtypes.AccountI
	if err := cc.encoding.InterfaceRegistry.UnpackAny(res.Account, &account); err != nil {
		return nil, err
	}
	return account, nil
}

func (cc *ChainClient) refreshAccount(ctx context.Context, acc *AccountSigner) error {
	account, err := cc.queryAccount(ctx, acc.Address)
	if err != nil {
		return err
	}
	acc.AccountNumber = account.GetAccountNumber()
	acc.Sequence = account.GetSequence()
	return nil
}

func (cc *ChainClient) BroadcastMsgs(ctx context.Context, acc *AccountSigner, fees sdk.Coins, gasLimit uint64, msgs ...sdk.Msg) (*sdk.TxResponse, error) {
	if len(msgs) == 0 {
		return nil, fmt.Errorf("no messages to broadcast")
	}
	acc.mu.Lock()
	defer acc.mu.Unlock()

	if err := cc.refreshAccount(ctx, acc); err != nil {
		return nil, err
	}

	limit := gasLimit
	if limit == 0 {
		limit = cc.GasLimit
	}
	if limit == 0 {
		limit = 300000
	}

	clientCtx := cc.clientCtx.WithKeyring(acc.Keyring).WithFromName(acc.Name).WithFromAddress(acc.Address)

	txf := tx.Factory{}.
		WithChainID(cc.ChainID).
		WithTxConfig(clientCtx.TxConfig).
		WithAccountRetriever(clientCtx.AccountRetriever).
		WithKeybase(acc.Keyring).
		WithSequence(acc.Sequence).
		WithAccountNumber(acc.AccountNumber)

	if cc.GasAdjustment > 0 {
		txf = txf.WithGasAdjustment(cc.GasAdjustment)
	}
	if limit > 0 {
		txf = txf.WithGas(limit)
	}
	if len(fees) > 0 {
		txf = txf.WithFees(fees.String())
	}

	txBuilder := clientCtx.TxConfig.NewTxBuilder()
	if err := txBuilder.SetMsgs(msgs...); err != nil {
		return nil, err
	}
	txBuilder.SetFeeAmount(fees)
	txBuilder.SetGasLimit(limit)

	if err := tx.Sign(txf, acc.Name, txBuilder, true); err != nil {
		return nil, err
	}

	txBytes, err := clientCtx.TxConfig.TxEncoder()(txBuilder.GetTx())
	if err != nil {
		return nil, err
	}

	res, err := clientCtx.BroadcastTx(txBytes)
	if err != nil {
		return nil, err
	}
	acc.Sequence++
	return res, nil
}

func (cc *ChainClient) HasPacketAcknowledgement(ctx context.Context, portID, channelID string, seq uint64) (bool, error) {
	req := &channeltypes.QueryPacketAcknowledgementRequest{
		PortId:    portID,
		ChannelId: channelID,
		Sequence:  seq,
	}
	res, err := cc.channelQuery.PacketAcknowledgement(ctx, req)
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			msg := strings.ToLower(st.Message())
			if strings.Contains(msg, "not found") || strings.Contains(msg, "does not exist") {
				return false, nil
			}
		}
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			return false, nil
		}
		return false, err
	}
	return len(res.GetAcknowledgement()) > 0, nil
}
