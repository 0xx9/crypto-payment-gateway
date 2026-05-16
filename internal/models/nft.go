package models

import "time"

type NFT struct {
	ID                string                 `json:"id"`
	UserID            string                 `json:"user_id"`
	WalletID          string                 `json:"wallet_id"`
	ContractAddress   string                 `json:"contract_address"`
	TokenID           string                 `json:"token_id"`
	TokenStandard     string                 `json:"token_standard"`
	Name              string                 `json:"name"`
	Description       string                 `json:"description"`
	ImageURL          string                 `json:"image_url"`
	MetadataURL       string                 `json:"metadata_url"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	BlockchainNetwork string                 `json:"blockchain_network"`
	OwnerAddress      string                 `json:"owner_address"`
	CreatorAddress    string                 `json:"creator_address"`
	Status            string                 `json:"status"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}

type NFTTransfer struct {
	ID                string    `json:"id"`
	NFTID             string    `json:"nft_id"`
	FromAddress       string    `json:"from_address"`
	ToAddress         string    `json:"to_address"`
	TxHash            string    `json:"tx_hash"`
	BlockchainNetwork string    `json:"blockchain_network"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
}

const (
	TokenStandardERC721  = "ERC721"
	TokenStandardERC1155 = "ERC1155"
	TokenStandardTONNFT  = "TON_NFT"
	TokenStandardBEP721  = "BEP721"
	TokenStandardBEP1155 = "BEP1155"
)
