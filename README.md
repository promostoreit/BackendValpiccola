# Backend Valpiccola — guida pratica

Questo backend fa tre cose:
- registra eventi dal sito (analytics interni);
- crea pagamenti con Stripe (prodotto singolo o carrello) e li salva in database;
- ascolta notifiche dal database (trigger) per inviare email/avvisi quando succede qualcosa.

Di seguito trovi come funziona, quali endpoint espone e quali variabili d’ambiente servono. Linguaggio semplice, niente fronzoli.

## Panoramica veloce

- Server HTTP (Gin) su porta 8080.
- Database: PostgreSQL.
- Stripe: creazione sessioni di checkout e ricezione webhook di completamento.
- Tabelle principali: `event`, `stripe_payments`, `cron_job_log`.
- Trigger PostgreSQL: notifiche su inserimenti in `event` e `stripe_payments` (cartella `sql/`).
- Listener lato Go: riceve le `pg_notify` e spedisce email/notifiche.

## Cosa succede, passo per passo

### 1) Eventi del sito
- Il front-end invia un JSON a `POST /record_event` con i dati dell’evento.
- Il backend salva una riga nella tabella `event` con:
  - `created_at` (timestamp)
  - `details` (JSON, contiene campi come `Event_name`, `Page`, `Details`...)
- Trigger nel DB:
  - se `Event_name = 'form_submission_touristic_guide'` → scatta `notify_touristic_guide_submission`;
  - se `Event_name = 'newsletter'` → scatta `notify_newsletter_submission`.
- Il listener Go è in ascolto su questi canali e, quando riceve il messaggio, invia le email relative (file `email_*.go`).

Endpoint coinvolto:
- `POST /record_event` (file `route_events.go`).

Tabelle/trigger:
- Tabella: `event`.
- Trigger SQL: `sql/NotifyGuidesFormSubmission.sql`, `sql/NotifyNewsletterSubmission.sql`.

### 2) Pagamenti Stripe
- Creazione checkout:
  - Prodotto singolo: `POST /create_checkout_session_product`.
  - Carrello con più prodotti: `POST /create_checkout_session_cart`.
- Il backend crea una sessione Stripe con importi e metadati (origine, id/slug prodotto, ecc.).
- Alla fine del pagamento, Stripe chiama il webhook: `POST /stripe-webhook`.
- Il webhook salva il pagamento in `stripe_payments`:
  - per prodotto singolo: 1 riga;
  - per carrello: una riga per ogni item del carrello.
- Trigger nel DB: su ogni INSERT in `stripe_payments` parte `notify_stripe_payment_received` con un JSON minimale (id prodotto, email, tipo, ecc.).
- Il listener Go riceve e invia la mail giusta in base al prodotto acquistato (mappa di ID nel file `guide_dispatcher.go`).

Endpoint coinvolti:
- `POST /create_checkout_session_product`
- `POST /create_checkout_session_cart`
- `POST /stripe-webhook`
- `POST /verify-guide-access` (ritorna `isAuthorized` se l’email ha almeno un pagamento registrato).

Tabelle/trigger:
- Tabella: `stripe_payments` (campi usati: `payment_id`, `origin`, `product_id`, `product_slug`, `product_type`, `amount`, `customer_email`, `status`, `cart_session_id`).
- Trigger SQL: `sql/NotifyStripePaymentReceived.sql`.

### 3) Listener/Trigger del database
- I file in `sql/` creano funzioni e trigger PostgreSQL che inviano notifiche con `pg_notify`.
- Il codice Go (`db_listener.go`) si connette e ascolta tre canali:
  - `notify_touristic_guide_submission`
  - `notify_newsletter_submission`
  - `notify_stripe_payment_received`
- Quando arriva un messaggio, chiama i rispettivi handler (in `guide_dispatcher.go`) che preparano e inviano le email.

Log/diagnostica:
- La funzione `LogCronExecution` salva esiti e messaggi di errore in `cron_job_log`.
- Alcuni errori/avvisi vengono anche inviati su Telegram (se configurato).

## Endpoint disponibili
- `GET /` → health check semplice.
- `POST /record_event` → registra un evento (salva su `event`).
- `POST /create_checkout_session_product` → crea sessione Stripe per un singolo prodotto.
- `POST /create_checkout_session_cart` → crea sessione Stripe per un carrello.
- `POST /verify-guide-access` → body `{ "email": "..." }` → risponde `{ "isAuthorized": true|false }` in base ai pagamenti salvati.
- `POST /stripe-webhook` → endpoint chiamato da Stripe al completamento del checkout.

Nota CORS:
- ENV=development/staging → CORS permissivo.
- ENV=production → si usano domini esatti in `ALLOWED_ORIGINS` (lista separata da virgole).

## Struttura del database (minima)
- `event`
  - colonne usate: `created_at`, `details` (JSON)
  - trigger: inviano notifiche su alcuni tipi di evento
- `stripe_payments`
  - colonne usate: `payment_id`, `origin`, `product_id`, `product_slug`, `product_type`, `amount`, `customer_email`, `status`, `cart_session_id`
  - trigger: notifica ogni pagamento inserito
- `cron_job_log`
  - colonne usate: `job_name`, `status` (boolean), `error_message`

Attenzione allo schema:
- Nel codice le query usano lo schema da `DB_SCHEMA` (es. `${DB_SCHEMA}.stripe_payments`).
- Nei file SQL i nomi non sono qualificati: assicurati che lo `search_path` di PostgreSQL punti allo stesso schema, oppure qualifica i nomi a mano.

## Configurazione (variabili d’ambiente)
Crea un file `.env` nella root con, ad esempio:

```
# Ambiente
ENV=development

# Database
DB_USER=postgres
DB_PASS=your_password
DB_HOST=localhost
DB_PORT=5432
DB_NAME=postgres
DB_SCHEMA=public

# CORS (solo produzione)
ALLOWED_ORIGINS=https://valpiccola.com,https://www.valpiccola.com

# Stripe
STRIPE_API_KEY=sk_live_o_test_...
STRIPE_TAX_RATE_ID=txr_...

# Telegram (opzionale, per avvisi)
TELEGRAM_BOT_TOKEN=123456:ABC...
TELEGRAM_CHAT_ID=123456789

# IPInfo (opzionale, arricchimento IP sugli eventi “Deep”)
IPINFO_TOKEN=your_token
```

Note pratiche:
- La porta è fissata a `8080` nel codice.
- `DB_SCHEMA` è necessario perché le query usano `${schema}.tabella`.

## Prima esecuzione
1) Prepara PostgreSQL (schema e tabelle minime).
- Le tabelle devono esistere prima di inserire/triggerare, sono disponibili in `sql/init.sql`.

2) Applica i trigger SQL (cartella `sql/`).
- Puoi eseguire i file `NotifyGuidesFormSubmission.sql`, `NotifyNewsletterSubmission.sql`, `NotifyStripePaymentReceived.sql` nel tuo schema.
- Ricorda: se usi uno schema diverso da `public`, imposta correttamente lo `search_path` o qualifica i nomi nei file.

3) Avvia il server.
- Assicurati che `.env` sia completo.
- Avvia:
  - `go run .`
  - Oppure builda: `go build -o backend && ./backend`

## Flussi tipici (in breve)
- Form guida turistica:
  1. Front-end invia evento → `/record_event`.
  2. DB salva su `event` → trigger manda `pg_notify`.
  3. Listener riceve → invia email di conferma.

- Acquisto guida digitale:
  1. Front-end crea sessione → `/create_checkout_session_product` (o `..._cart`).
  2. Utente paga → Stripe chiama `/stripe-webhook`.
  3. Backend salva in `stripe_payments` → trigger manda `pg_notify`.
  4. Listener riceve → invia email con la guida corretta.
  5. Accesso verificabile via `/verify-guide-access` con l’email usata.

## Troubleshooting rapido
- “Database error” nei log: controlla credenziali, rete e che lo schema/tabelle esistano.
- Nessuna email dopo un acquisto: verifica che il trigger su `stripe_payments` sia attivo e che il listener stia girando (è avviato in goroutine all’avvio dell’app).
- CORS in produzione: assicurati che `ALLOWED_ORIGINS` contenga esattamente i domini da cui arriva il front-end.
- Webhook Stripe: l’endpoint deve essere raggiungibile da Stripe. In locale usa un tunnel (es. ngrok) e aggiorna l’URL nel pannello Stripe.