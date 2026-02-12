# WhisperBot

A Telegram bot that allows users to send private "whispers" (messages) to other users using **inline queries**. The recipient can read the whisper directly in a private chat with the bot.

---

## Features

- Send private messages via inline queries.
- Only the intended recipient can read the message.
- Messages are marked as read after being viewed.
- Simple inline buttons for reading whispers.
- Handles users who haven't started the bot yet.
- Replace "API_KEY" in main.go with your actual Telegram bot token.

---

## Installation

1. **Clone the repository**:
   ```bash
   git clone https://github.com/Shredder9/najva_bot.git
   cd najva_bot
   go run main.go
   ```
