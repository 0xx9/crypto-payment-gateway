DROP TRIGGER IF EXISTS update_exchange_rates_updated_at ON exchange_rates;
DROP TRIGGER IF EXISTS update_payment_requests_updated_at ON payment_requests;
DROP TRIGGER IF EXISTS update_wallets_updated_at ON wallets;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS withdrawals;
DROP TABLE IF EXISTS exchange_rates;
DROP TABLE IF EXISTS webhooks;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS payment_requests;
DROP TABLE IF EXISTS wallets;
DROP TABLE IF EXISTS users;
