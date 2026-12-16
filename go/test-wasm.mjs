import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import './wasm_exec.js'

const go = new Go()
const ready = new Promise((resolve) => {
    globalThis.onWasmInitialized = resolve
})
const bytes = readFileSync(process.argv[2] || 'main.wasm')
const { instance } = await WebAssembly.instantiate(bytes, go.importObject)
go.run(instance)
await ready
assert.equal(XrayGetVersion(), readFileSync('xray-version.txt', 'utf8').trim().slice(1))

const outbound = (streamSettings) => ({ outbounds: [{ protocol: 'freedom', streamSettings }] })
const tls = (fingerprint) => outbound({ security: 'tls', tlsSettings: { fingerprint } })
const valid = [
    {},
    outbound({ network: 'kcp', kcpSettings: {} }),
    outbound({ network: 'xhttp', xhttpSettings: {} }),
    tls('chrome'),
    tls('randomized'),
    { routing: { rules: [{ type: 'field', ip: ['geoip:cn'], outboundTag: 'direct' }] } },
    { api: { tag: 'api', services: ['HandlerService', 'StatsService', 'RoutingService'] } },
    {
        outbounds: [
            {
                protocol: 'vless',
                streamSettings: { security: 'tls' },
                settings: {
                    vnext: [
                        {
                            address: 'example.com',
                            port: 443,
                            users: [{ id: 'user', encryption: 'none' }]
                        }
                    ]
                }
            }
        ]
    }
]
const invalid = [
    tls('unknown-fingerprint'),
    outbound({ network: 'unknown' }),
    { outbounds: [{ protocol: 'unknown' }] }
]

for (const config of valid) {
    const json = JSON.stringify(config)
    assert.equal(XrayParseConfig(json), null, json)
}
for (const config of invalid) {
    const json = JSON.stringify(config)
    assert.equal(typeof XrayParseConfig(json), 'string', json)
}
assert.equal(typeof XrayParseConfig('{'), 'string')

// Xray keeps timers alive after validation.
process.exit(0)
