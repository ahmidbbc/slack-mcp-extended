# slack-mcp-extended

An extended Slack MCP server that exposes what the official Slack MCP omits: full message attachments, Block Kit payloads, file content, pinned messages, bookmarks, user presence, custom emojis, and write operations (post, update, delete, react).

Built in Go using the [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).

## Tools

| Tool | Description |
|------|-------------|
| `get_messages_with_attachments` | Channel history with full attachments, blocks, and file metadata |
| `get_thread_with_attachments` | Full thread replies including attachments and blocks |
| `get_pinned_messages` | All pinned messages in a channel |
| `get_channel_bookmarks` | All bookmarks saved in a channel |
| `get_user_presence` | Real-time presence status (active, away, DND) |
| `get_custom_emojis` | All custom emojis in the workspace |
| `get_file_content` | Download file content via a Slack private URL |
| `post_message` | Send a message (supports threading) |
| `update_message` | Edit an existing bot message |
| `delete_message` | Delete a bot message |
| `add_reaction` | Add an emoji reaction to a message |
| `get_reactions` | Get all reactions on a message |

## Requirements

- A Slack bot token (`xoxb-...`) with the following OAuth scopes:
  - `channels:history`, `groups:history`, `im:history`, `mpim:history`
  - `channels:read`, `groups:read`
  - `pins:read`
  - `bookmarks:read`
  - `users:read`
  - `emoji:read`
  - `files:read`
  - `chat:write`
  - `reactions:write`, `reactions:read`

## Installation

### From source

```bash
git clone https://github.com/ahmidbbc/slack-mcp-extended
cd slack-mcp-extended
make build        # produces bin/slack-mcp-extended
make install      # copies to /usr/local/bin
```

### With Docker

```bash
docker build -t slack-mcp-extended .
docker run --rm -e SLACK_TOKEN=xoxb-... slack-mcp-extended
```

## Configuration

### Claude Desktop

Add to `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "slack-extended": {
      "command": "slack-mcp-extended",
      "env": {
        "SLACK_TOKEN": "xoxb-your-token-here"
      }
    }
  }
}
```

### Claude Code

```bash
claude mcp add slack-extended slack-mcp-extended --env SLACK_TOKEN=xoxb-your-token-here
```

Or with Docker:

```bash
claude mcp add slack-extended -- docker run --rm -i -e SLACK_TOKEN=xoxb-your-token-here slack-mcp-extended
```

### Environment variable

```bash
export SLACK_TOKEN=xoxb-your-token-here
slack-mcp-extended
```

### Flag

```bash
slack-mcp-extended --token xoxb-your-token-here
```

## Transport

The server runs over **stdio** (standard MCP transport), making it compatible with any MCP host.

## License

MIT
