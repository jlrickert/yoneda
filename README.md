# yoneda

Yoneda gives AI agents memory. It is also the name of the agent that uses it.

Agents forget everything between conversations, and what they do remember tends to end up in one undifferentiated pile. Yoneda keeps four kinds of memory apart, because each is written, read, and trusted differently:

- **Procedural memory: what an agent knows how to do.** A flat list of skills. Each skill carries a log of what agents learned while using it. In a team, groups, roles, and policies decide who can see and use which skills.
- **Working memory: a scratchpad for the task at hand.** A markdown file the agent writes freely, tied to the conversation it belongs to.
- **Chat history and search.** Past conversations, kept and searchable.
- **Durable memory: what is worth keeping.** A graph of knowledge, built up through drafts. An agent revises a draft until it is right, and a person applies it.

> **Status:** early scaffold. The programs start, and none of the memory above is built yet.

## Install

There are no releases yet. Build from source with Go 1.26 or later:

```sh
go install github.com/jlrickert/yoneda/cmd/yonedad@latest
go install github.com/jlrickert/yoneda/cmd/yoneda@latest
```

## Use

Yoneda has two programs:

| Program   | What it does                                                                     |
| --------- | -------------------------------------------------------------------------------- |
| `yonedad` | The server. `yonedad serve` runs it on `127.0.0.1:8090`.                         |
| `yoneda`  | The command line. `yoneda mcp` runs the MCP server that an agent connects to. |

To connect an MCP client such as Claude Code, register `yoneda mcp` as a stdio server:

```sh
claude mcp add yoneda -- yoneda mcp
```

Configuration and everything else about running yoneda is in the [documentation](docs/README.md).

## Contributing

To work on yoneda itself, start with [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache-2.0](LICENSE)
