-- NFTs table
CREATE TABLE IF NOT EXISTS nfts (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    wallet_id VARCHAR(36) NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    contract_address VARCHAR(255) NOT NULL,
    token_id VARCHAR(255) NOT NULL,
    token_standard VARCHAR(20) NOT NULL,
    name VARCHAR(500),
    description TEXT,
    image_url TEXT,
    metadata_url TEXT,
    metadata JSONB,
    blockchain_network VARCHAR(20) NOT NULL,
    owner_address VARCHAR(255) NOT NULL,
    creator_address VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_nfts_user_id ON nfts(user_id);
CREATE INDEX idx_nfts_wallet_id ON nfts(wallet_id);
CREATE INDEX idx_nfts_contract_token ON nfts(contract_address, token_id);
CREATE INDEX idx_nfts_owner ON nfts(owner_address);
CREATE UNIQUE INDEX idx_nfts_unique ON nfts(contract_address, token_id, blockchain_network);

-- NFT Transfers table
CREATE TABLE IF NOT EXISTS nft_transfers (
    id VARCHAR(36) PRIMARY KEY,
    nft_id VARCHAR(36) NOT NULL REFERENCES nfts(id) ON DELETE CASCADE,
    from_address VARCHAR(255) NOT NULL,
    to_address VARCHAR(255) NOT NULL,
    tx_hash VARCHAR(255) NOT NULL,
    blockchain_network VARCHAR(20) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_nft_transfers_nft_id ON nft_transfers(nft_id);
CREATE INDEX idx_nft_transfers_tx_hash ON nft_transfers(tx_hash);
CREATE INDEX idx_nft_transfers_from ON nft_transfers(from_address);
CREATE INDEX idx_nft_transfers_to ON nft_transfers(to_address);

-- Add trigger for NFTs updated_at
CREATE TRIGGER update_nfts_updated_at BEFORE UPDATE ON nfts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
