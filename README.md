# chat-cli
## Simple terminal chat

A minimal CLI chat application to send and receive messages. It stores the chat history in a local file, allowing you to recall previous conversations.

## What it does
chat-cli allows you to send and receive messages in a simple terminal interface. It stores the chat history in a JSON file, making it easy to recall previous conversations. This project exists to demonstrate a basic chat functionality using Go.

## Install
```bash
go get github.com/SamyAlderson/chat-cli
```

## Usage
```bash
# Start the chat server
chat-cli server

# Connect to the chat server
chat-cli client

# Send a message
echo "Hello!" | chat-cli client

# Quit the client
Ctrl+C
```

## Build from source
```bash
go get && go build
```

## Project structure
- `chat-cli.go`: The main chat application
- `server.go`: The chat server implementation
- `client.go`: The chat client implementation

## License
MIT License

Copyright (c) 2026 SamyAlderson

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.