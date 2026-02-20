-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1) AFFILIATES TABLE (ต้องมาก่อน เพราะมี FK อ้างอิงเยอะ)
CREATE TABLE IF NOT EXISTS affiliates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    master_affiliate UUID,
    balance DOUBLE PRECISION DEFAULT 0,
    CONSTRAINT fk_master FOREIGN KEY (master_affiliate) REFERENCES affiliates(id)
);

-- 2) USERS TABLE
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username TEXT NOT NULL,
    balance DOUBLE PRECISION DEFAULT 0,
    affiliate_id UUID NULL,
    CONSTRAINT fk_user_affiliate FOREIGN KEY (affiliate_id) REFERENCES affiliates(id)
);

-- 3) PRODUCTS TABLE
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    quantity INTEGER NOT NULL,
    price DOUBLE PRECISION NOT NULL
);

-- 4) COMMISSIONS TABLE
CREATE TABLE IF NOT EXISTS commissions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL,
    affiliate_id UUID NOT NULL,
    amount DOUBLE PRECISION NOT NULL,
    CONSTRAINT fk_commission_affiliate FOREIGN KEY (affiliate_id) REFERENCES affiliates(id)
);
