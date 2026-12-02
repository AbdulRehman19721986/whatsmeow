# REDX bot integration notes for whatsmeow

This fork is intended to be used as the Go WhatsApp transport in a future REDX bot adapter. It is not a drop-in replacement for the Baileys Node package and it does not implement bot commands such as .vv.

## Pair with the REDX code

1. Create a persistent whatsmeow SQL store and load the same device record on every restart.
2. Create the client with whatsmeow.NewClient(device, logger), register event handlers, then call Connect().
3. Wait for the events.QR event (or the first code from GetQRChannel) before requesting a phone-link code.
4. Call PairPhoneWithCode(ctx, "+<country><number>", whatsmeow.DefaultREDXPairingCode, true, whatsmeow.PairClientChrome, "Chrome (Android)").
5. Keep the SQL database and device record. On restart, load that same device and connect; do not create a new device or pair again unless the account was explicitly unlinked.

PairPhoneWithCode accepts an empty code as the default REDXMINI, normalizes lowercase input, and rejects anything other than eight ASCII letters/digits. PairPhone remains available for Whatsmeow's normal random-code flow.

## View Once and .vv adapter contract

- A successfully received View Once message is delivered as *events.Message. Check IsViewOnce, IsViewOnceV2 and IsViewOnceV2Extension; use Message for the unwrapped payload and RawMessage when the original wrapper is required.
- Download only media actually delivered to this companion, using client.DownloadAny(ctx, evt.Message). Keep the operation in memory or stream it in the bot adapter as appropriate; do not invent a media payload when WhatsApp did not send one.
- If WhatsApp sends an unavailable fanout, the client emits *events.UndecryptableMessage with IsUnavailable=true and UnavailableType=events.UnavailableTypeViewOnce. Show an unavailable placeholder and do not request a resend for this intentional View Once case.
- The .vv command, authorization checks, reply behavior and Chrome Ubuntu → Android handoff belong in the REDX bot adapter. This library only supplies protocol events, session and media APIs.

## Encrypted edits and message secrets

Whatsmeow already provides Client.DecryptSecretEncryptedMessage(ctx, evt) for supported secret-encrypted message operations, including MESSAGE_EDIT. The bot's message store must preserve the original message's MessageContextInfo.MessageSecret and the target message key. If the secret or target message is missing, decryption cannot be reconstructed; do not strip these fields when normalizing or persisting messages.

## Media, encryption and identity

- Use whatsmeow's native Signal session store and message encryption. Do not copy Baileys auth files into the whatsmeow database.
- Use DownloadAny for received encrypted attachments so the library can perform WhatsApp media decryption and integrity checks.
- The native SQL store persists device identity, Signal sessions, sender keys, prekeys and LID mappings. Keep the database durable and back it up before upgrades.
- Baileys and whatsmeow auth formats are not declared compatible. Plan for one explicit phone re-pair while retaining the old Baileys auth folder as rollback.

## Current limitations

This is a protocol library, not a complete bot runtime. Exact Baileys event-shape parity, all media CDN retry variants, every Chrome/Android reconnect edge case and the bot-side .vv workflow still require integration tests against a dedicated WhatsApp test account. Never connect two engines simultaneously using the same WhatsApp session.
