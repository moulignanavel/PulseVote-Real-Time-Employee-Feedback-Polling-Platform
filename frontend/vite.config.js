import os from 'node:os'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

function detectLanIPv4() {
  const interfaces = os.networkInterfaces()
  const candidates = []
  for (const [name, addrs] of Object.entries(interfaces)) {
    for (const addr of addrs || []) {
      if (addr.family === 'IPv4' && !addr.internal && !addr.address.startsWith('169.254.')) {
        candidates.push({ name, address: addr.address })
      }
    }
  }
  const preferred =
    candidates.find((c) => /wi-?fi|wlan|ethernet/i.test(c.name)) || candidates[0]
  return preferred ? preferred.address : ''
}

function forceLocalOrigin(proxyReq) {
  proxyReq.setHeader('Origin', 'http://localhost:5173')
}

function createProxyConfig() {
  return {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true,
      configure: (proxy) => {
        proxy.on('proxyReq', forceLocalOrigin)
      },
    },
    '/ws': {
      target: 'ws://localhost:8080',
      changeOrigin: true,
      ws: true,
      configure: (proxy) => {
        proxy.on('proxyReqWs', forceLocalOrigin)
      },
    },
  }
}

// https://vite.dev/config/
export default defineConfig(({ command }) => {
  const lanIp = command === 'serve' ? detectLanIPv4() : ''
  const lanOrigin = lanIp ? `http://${lanIp}:5173` : ''

  return {
    plugins: [react(), tailwindcss()],
    define: {
      'import.meta.env.VITE_LAN_ORIGIN': JSON.stringify(lanOrigin),
    },
    server: {
      host: true,
      allowedHosts: true,
      port: 5173,
      strictPort: true,
      proxy: createProxyConfig(),
    },
    preview: {
      host: true,
      allowedHosts: true,
      port: 5173,
      strictPort: true,
      proxy: createProxyConfig(),
    },
  }
})
