# ADR-022: Database Integrity and Idempotent Processing

## 1. The Problem
- Timeout ke baad retry duplicate payment create kar sakta hai.
- Sirf memory deduplication restart ke baad lost ho jaati hai.

## 2. My Decision & Why
- Maine durable unique idempotency key चुनी; exactly-once delivery claim reject kiya.
- Same key replay par stored outcome return karna design hai.

## 3. How It Works in Code
- `apps/payment-core/main.py`: SQLite table mein idempotency key primary key hai.
- Handler existing result check karta hai aur integrity collision handle karta hai.
- `apps/payment-core/test_payment.py`: replay aur concurrent same-key tests.

## 4. Interview Cross-Question Shield
- Current lock process-local hai; multiple instances ke liye DB-level atomicity/coordination chahiye.
- Yeh SQLite example hai, production settlement ya bank integration ka claim nahi.
