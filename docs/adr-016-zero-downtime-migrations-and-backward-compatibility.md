# ADR-016: Backward-Compatible Contract Evolution

## 1. The Problem
- Client aur server ek hi time deploy nahi hote.
- Silent schema change existing automation tod sakta hai.

## 2. My Decision & Why
- Maine additive changes aur strict input validation चुनी; ambiguous input reject kiya.
- Breaking API change ho to versioned route use karunga.

## 3. How It Works in Code
- `platform-guardrail/main.go`: unknown fields aur trailing JSON reject.
- `apps/payment-core/main.py`: `/api/v1/` route aur Pydantic request validation.
- Contract change par matching tests aur docs update hote hain.

## 4. Interview Cross-Question Shield
- Strict validation old clients ko reject kar sakti hai; rollout se pehle compatibility check karunga.
- Repo mein general zero-downtime DB migration framework implemented nahi hai.
