# Usage Guide

## Input workflow

PicoChat uses raw input mode for multiline prompts.

- Submit prompt: `Ctrl+D` (EOF)
- Cancel input: `Esc` (or `Ctrl+C`)
- Browse prompt history: Up/Down arrows

### Examples

Single line:

```text
[1]❯ Tell me a joke! [Ctrl]+D
```

Commands (everything starting with a slash) can be sent with [Return]:

```text
[1]❯ /models ↵
```

Multiline:

```text
[1]❯ Hello, PicoChat! ↵
How are you today? ↵
↵
[Ctrl]+D
```

stdin pipe:

```bash
echo "Write a haiku about cheese" | picochat
```

Immediate prompt:

```bash
picochat -quiet -prompt "Write a haiku about cheese"
```

Prompt combined with piped input:

```bash
cat address.csv | picochat -prompt "Convert this csv into padded markdown table"
```

The `-prompt` value is sent immediately as user content and the program exits
after the response. When stdin is piped, its contents are appended to the
prompt as additional user content. Combined prompt input is never interpreted
as a PicoChat command, even when it starts with `/`; use stdin or interactive
input without `-prompt` when you need to execute a command.

Piped command example:

```bash
echo "/models" | picochat
```

Windows UTF-8 setup:

```text
chcp 65001
```

## Command-line arguments

| Argument   | Description                   |
| ---------- | ----------------------------- |
| `-config`  | Load a configuration file     |
| `-schema`  | Path to JSON schema file      |
| `-history` | Load a specific session       |
| `-image`   | Path to image file            |
| `-model`   | Override configured model     |
| `-output`  | Response output format        |
| `-prompt`  | Send an immediate user prompt |
| `-quiet`   | Suppress app messages         |
| `-version` | Show version and exit         |

NOTE: The `-quiet` flag suppresses PicoChat application messages. Quiet mode is enabled automatically whenever stdin is non-interactive, such as in a pipeline. In interactive mode, use `-quiet` only when you want to suppress those messages.


## Commands

| Command        | Description                                       |
| -------------- | ------------------------------------------------- |
| `[Ctrl]+D`     | Submit multiline input                            |
| `[Esc]`        | Cancel multiline input and return to prompt       |
| `[Ctrl]+C`     | Cancel multiline input and return to prompt       |
| `[Up]/[Down]`  | Browse prompt history (commands only)             |
| `/copy`, `/c`  | Copy selected answer to clipboard                 |
| `/paste`, `/v` | Paste clipboard content as user input and send    |
| `/chat`        | List and switch chat sessions                     |
| `/info`        | Show system information                           |
| `/trim`        | Remove all elements after given index             |
| `/message`     | Show message(s) from chat history                 |
| `/load`        | Load chat history from file                       |
| `/save`        | Save current chat history to file                 |
| `/models`      | List downloaded models (and switch models)        |
| `/clear`       | Clear chat history (retaining system prompt)      |
| `/compact`     | Summarize and compact retained conversation       |
| `/set`         | Set configuration variables (`key=value`)         |
| `/image`       | Set image file path                               |
| `/retry`       | Resend chat history excluding last answer         |
| `/bye`         | Quit PicoChat                                     |
| `/help`, `/?`  | Show available commands                           |

### Command details

`/load <filename|#<index>>`:
- Without argument: lists history files and asks for selection.
- Empty input cancels loading.
- `.chat` suffix is optional.

`/save <filename>`:
- Without argument: uses a timestamp filename (for example `2025-05-11_20-26-32.chat`).

`/chat`, `/chat new`, `/chat <number>`, `/chat copy`, `/chat copy <index>`: 
- Without argument: lists current sessions.
- `new`: creates a new chat session.
- Number: switches to the chat session by number.
- `copy`: copies the current chat to a new session.
- Index: copies the chat up to the message with specific index.

`/copy`, `/copy code`, `/copy think`, `/copy #<index>`, `/copy <role>`, `/copy all`:
- Without argument: copies latest assistant content.
- `code`: copies first fenced code block.
- `think`: includes reasoning section.
- `all` : copies full conversation without any ANSI formatting.
- Index: copies message with specific index number.
- Role: copies latest message by role.

`/paste`, `/paste <key>`:
- Without argument: pastes clipboard content as user prompt and sends request
- `<key>` prepends a template‑stored instruction from the config file to the clipboard content.

`/models <index>`:
- Without argument: lists models.
- With index: switches model from cached model list.

`/set <key=value>`:
- Without argument: shows current configurable values.
- With argument: changes runtime setting without altering the config file.

`/message <role>`, `/message #<index>`, `/message all`:
- Without argument: shows latest message.
- Role: shows latest message for that role.
- Index: shows specific history item.
- `all`: shows full conversation with role formatting.

`/trim <index>`:
- Keeps all history entries from `0` up to and including `<index>`, and removes everything after it.
- If the last entry is an assistant reply, continue with your next normal prompt.
- If the last entry is a user prompt, continue with `/retry` to avoid two user prompts in a row.
- Use `/message all` to inspect the full numbered history before choosing the index and trimming.

`/compact`:
- Requests a concise continuation summary of the currently retained conversation.
- Replaces the retained history with the system prompt, a summary marker, and the generated assistant summary.
- Requires at least three retained messages and does not accept arguments.
- Refuses to run when structured output is enabled through a JSON schema.
- If the summary request or compaction fails, the original history is restored. Normal failed prompts remain available for `/retry`.
- Messages already removed by automatic context trimming cannot be recovered by `/compact`.
- A pending image is discarded before the temporary summary request starts. Successful compaction also drops all images already stored in the conversation history.

`/? envs`, `/? templates`:
- `envs`: shows environment variable status table.
- `templates`: shows template key and description table.
