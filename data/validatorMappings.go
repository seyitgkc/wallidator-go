package data

import (
	AeternityValidator "wallidator-go/validators/ae_validator"
	AlgorandValidator "wallidator-go/validators/algo_validator"
	ArdorValidator "wallidator-go/validators/ardr_validator"
	AtomValidator "wallidator-go/validators/atom_validator"
	AvaxValidator "wallidator-go/validators/avax_validator"
	BandValidator "wallidator-go/validators/band_validator"
	BitcoinValidator "wallidator-go/validators/bitcoin_validator"
	BEP2Validator "wallidator-go/validators/bnb_validator"
	BTSValidator "wallidator-go/validators/bts_validator"
	CardanoValidator "wallidator-go/validators/cardano_validator"
	DashValidator "wallidator-go/validators/dash_validator"
	EOSValidator "wallidator-go/validators/eos_validator"
	EthereumValidator "wallidator-go/validators/ethereum_validator"
	HBARValidator "wallidator-go/validators/hbar_validator"
	ICONValidator "wallidator-go/validators/icx_validator"
	IOSTValidator "wallidator-go/validators/iost_validator"
	LiskValidator "wallidator-go/validators/lisk_validator"
	LitecoinValidator "wallidator-go/validators/ltc_validator"
	StellarValidator "wallidator-go/validators/lumen_validator"
	MoneroValidator "wallidator-go/validators/monero_validator"
	NanoValidator "wallidator-go/validators/nano_validator"
	NEMValidator "wallidator-go/validators/nem_validator"
	RippleValidator "wallidator-go/validators/ripple_validator"
	RoninValidator "wallidator-go/validators/ronin_validator"
	SiacoinValidator "wallidator-go/validators/sc_validator"
	SolanaValidator "wallidator-go/validators/sol_validator"
	SteemValidator "wallidator-go/validators/steem_validator"
	SyscoinValidator "wallidator-go/validators/sys_validator"
	TronValidator "wallidator-go/validators/tron_validator"
	TezosValidator "wallidator-go/validators/xtz_validator"
	ZcashValidator "wallidator-go/validators/zcash_validator"
	ZilliqaValidator "wallidator-go/validators/zil_validator"
)

var Validators = make(map[string]func(string) bool)

func initializeValidators() {
	Validators["AE"] = AeternityValidator.IsValidAddress
	Validators["ALGO"] = AlgorandValidator.IsValidAddress
	Validators["ARDR"] = ArdorValidator.IsValidAddress
	Validators["ATOM"] = AtomValidator.IsValidAddress
	Validators["BSC"] = EthereumValidator.IsValidAddress
	Validators["BTC"] = BitcoinValidator.IsValidAddress
	Validators["BNB"] = BEP2Validator.IsValidAddress
	Validators["ETH"] = EthereumValidator.IsValidAddress
	Validators["SEGWITBTC"] = BitcoinValidator.IsValidAddress
	Validators["BTS"] = BTSValidator.IsValidAddress
	Validators["ADA"] = CardanoValidator.IsValidAddress
	Validators["EOS"] = EOSValidator.IsValidAddress
	Validators["HBAR"] = HBARValidator.IsValidAddress
	Validators["ICX"] = ICONValidator.IsValidAddress
	Validators["IOST"] = IOSTValidator.IsValidAddress
	Validators["LSK"] = LiskValidator.IsValidAddress
	Validators["XLM"] = StellarValidator.IsValidAddress
	Validators["NANO"] = NanoValidator.IsValidAddress
	Validators["XEM"] = NEMValidator.IsValidAddress
	Validators["XRP"] = RippleValidator.IsValidAddress
	Validators["SC"] = SiacoinValidator.IsValidAddress
	Validators["STEEM"] = SteemValidator.IsValidAddress
	Validators["SYS"] = SyscoinValidator.IsValidAddress
	Validators["ZIL"] = ZilliqaValidator.IsValidAddress
	Validators["RON"] = RoninValidator.IsValidAddress
	Validators["BCH"] = BitcoinValidator.IsValidAddress
	Validators["MATIC"] = EthereumValidator.IsValidAddress
	Validators["LTC"] = LitecoinValidator.IsValidAddress
	Validators["ZEC"] = ZcashValidator.IsValidAddress
	Validators["AVAX"] = AvaxValidator.IsValidAddress
	Validators["DASH"] = DashValidator.IsValidAddress
	Validators["XMR"] = MoneroValidator.IsValidAddress
	Validators["SOL"] = SolanaValidator.IsValidAddress
	Validators["TRX"] = TronValidator.IsValidAddress
	Validators["XTZ"] = TezosValidator.IsValidAddress
	Validators["BAND"] = BandValidator.IsValidAddress
}
