<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/header-dark.svg">
  <img src=".github/header-light.svg" alt="world" height="140">
</picture>

Minecraft: Bedrock Edition worlds in Go

[![Minecraft](https://img.shields.io/badge/minecraft-1.26.70-black)](https://helixbedrock.com/progress/)
[![License](https://img.shields.io/badge/license-noncommercial-orange)](LICENSE)
[![Discord](https://img.shields.io/discord/1568071670097518763?label=discord&logo=discord&logoColor=white&color=5865F2)](https://discord.gg/Fbmc69Gqr7)

</div>

Reads and writes the official server's worlds byte for byte, and has Helix's own faster format, with conversion
both ways. Part of [Helix](https://github.com/helix-bedrock/helix), but any Go project can use it.

```shell
go get github.com/helix-bedrock/world
```

## More

- [Example, packages and supported versions](docs/README.md)
- [What works and what is missing](STATUS.md)
- [Layout of the code](LAYOUT.md)
- [Contributing](https://github.com/helix-bedrock/.github/blob/main/CONTRIBUTING.md) and [AI policy](https://github.com/helix-bedrock/.github/blob/main/AI_POLICY.md)

## License

Free for noncommercial use: run servers with it, even ones that make money, and sell your own plugins, but
never sell Helix itself. See [LICENSE](LICENSE), the [extra permissions](ADDITIONAL-PERMISSIONS.md) and
[NOTICE.md](NOTICE.md). Not an official Minecraft product; not approved by or associated with Mojang or
Microsoft.

Code from goleveldb, Dragonfly and worldupgrader, and pmmp's schemas, keep their own licenses; see
[CREDITS.md](CREDITS.md).
