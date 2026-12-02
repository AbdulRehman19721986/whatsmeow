# whatsmeow
[![Go Reference](https://pkg.go.dev/badge/go.mau.fi/whatsmeow.svg)](https://pkg.go.dev/go.mau.fi/whatsmeow)

whatsmeow is a Go library for the WhatsApp web multidevice API.

## Discussion
Matrix room: [#whatsmeow:maunium.net](https://matrix.to/#/#whatsmeow:maunium.net)

For questions about the WhatsApp protocol (like how to send a specific type of
message), you can also use the [WhatsApp protocol Q&A] section on GitHub
discussions.

[WhatsApp protocol Q&A]: https://github.com/tulir/whatsmeow/discussions/categories/whatsapp-protocol-q-a

## Usage
The [godoc](https://pkg.go.dev/go.mau.fi/whatsmeow) includes docs for all methods and event types.
There's also a [simple example](https://pkg.go.dev/go.mau.fi/whatsmeow#example-package) at the top.

## Features
Most core features are already present:

* Sending messages to private chats and groups (both text and media)
* Receiving all messages
* Managing groups and receiving group change events
* Joining via invite messages, using and creating invite links
* Sending and receiving typing notifications
* Sending and receiving delivery and read receipts
* Reading and writing app state (contact list, chat pin/mute status, etc)
* Sending and handling retry receipts if message decryption fails
* Sending status messages (experimental, may not work for large contact lists)

Things that are not yet implemented:

* Sending broadcast list messages (this is not supported on WhatsApp web either)
* Calls


## REDX Whatsmeow compatibility profile

This fork defaults new companion registrations to the REDX Android-phone profile used for View Once fanout: Chrome / Android 15 device properties with the compatible client payload identity. WhatsApp still decides which View Once media it sends to a companion; a client cannot decrypt media that the server does not deliver. An unavailable View Once fanout is surfaced as `events.UndecryptableMessage` with `UnavailableTypeViewOnce`; whatsmeow acknowledges it without requesting a placeholder resend that cannot restore the withheld media.

Phone-code pairing supports the REDX eight-character code. Call `Client.PairPhoneWithCode(ctx, phone, "REDXMINI", true, whatsmeow.PairClientAndroid, "Chrome (Android)")`. An empty code also selects `REDXMINI`; custom codes are trimmed, uppercased, and validated as exactly eight ASCII letters or digits. The existing `PairPhone` method retains its random-code behavior.

Whatsmeow continues to own Signal encryption/decryption, encrypted media upload/download, and SQLite-backed device/session persistence. Encrypted `MESSAGE_EDIT` payloads can be decoded with `Client.DecryptSecretEncryptedMessage` when the original message secret is available. The library exposes View Once state on message events; bot commands such as `.vv` remain bot-side behavior and must be wired to these events by the bot adapter. Existing Baileys auth files are not compatible with the whatsmeow store; use a separate Go session and pair it once.


## REDX bot integration

See docs/REDX-BOT-INTEGRATION.md for the pairing, durable Go session, View Once, .vv, encrypted edit, and media integration contract. The exported DefaultREDXPairingCode constant is REDXMINI.
