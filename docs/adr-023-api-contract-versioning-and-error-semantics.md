# ADR-023: Versioned API Contracts and Error Semantics

## 1. The Problem
- Client aur server releases alag time par ho sakte hain.
- Unstable errors client retry aur debugging ko unreliable banate hain.

## 2. My Decision & Why
- Maine explicit versioned routes aur boundary validation चुनी.
- Invalid request par predictable HTTP error; internal details expose nahi karunga.

## 3. How It Works in Code
- `apps/payment-core/main.py`: `POST /api/v1/pay` payment route.
- Pydantic `PaymentRequest`: IBAN checksum aur amount bounds validate karta hai.
- `apps/payment-core/test_payment.py`: auth, validation, region, replay aur health tests.

## 4. Interview Cross-Question Shield
- Multiple API versions maintain karne padenge; deprecation window aur compatibility tests rakhunga.
- Yeh Payment Core example hai, shared repo-wide API specification nahi.
