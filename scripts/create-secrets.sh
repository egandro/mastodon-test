#!/bin/bash
echo "SECRET_KEY_BASE=$(openssl rand -hex 64)"
echo "OTP_SECRET=$(openssl rand -hex 64)"
echo "PAPERCLIP_SECRET=$(openssl rand -hex 64)"
echo "ACTIVE_RECORD_ENCRYPTION_DETERMINISTIC_KEY=$(openssl rand -hex 64)"
echo "ACTIVE_RECORD_ENCRYPTION_KEY_DERIVATION_SALT=$(openssl rand -hex 64)"
echo "ACTIVE_RECORD_ENCRYPTION_PRIMARY_KEY=$(openssl rand -hex 64)"
