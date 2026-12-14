# gonzbd plugin SDK

gonzbd plugins come in three kinds that share one manifest, one capability model
and one host API: JavaScript (`js`), WebAssembly (`wasm`) and remote HTTP
services (`remote`). The full reference is [docs/plugins.md](../docs/plugins.md).

| Directory                                        | What it is                                                                            |
| ------------------------------------------------ | ------------------------------------------------------------------------------------- |
| [`examples/js-hello`](examples/js-hello)         | A JavaScript plugin: one file, no build step, no Node.js.                             |
| [`examples/wasm-hello`](examples/wasm-hello)     | A Go plugin built to WebAssembly with the standard toolchain.                         |
| [`examples/remote-hello`](examples/remote-hello) | A small Go HTTP service that gonzbd posts events to.                                  |
| [`go/gonzbdplugin`](go/gonzbdplugin)             | The Go helper package for the WebAssembly host ABI (also builds natively, for tests). |

Every example has a `gonzbd-plugin.json`. To try one, copy its folder (with the
built file, for the WebAssembly one) to `plugins/<id>/` in gonzbd's state
directory, then:

```sh
curl -X POST -H "Authorization: Bearer $TOKEN" http://gonzbd:8080/api/v1/plugins/rescan
curl -X POST -H "Authorization: Bearer $TOKEN" http://gonzbd:8080/api/v1/plugins/js-hello/enable
curl -H "Authorization: Bearer $TOKEN" http://gonzbd:8080/api/v1/plugins/js-hello/log
```

The `$TOKEN` is an admin token (Settings, API access). The folder's name must be
the manifest's `id`.
