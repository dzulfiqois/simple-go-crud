import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    host: true,      // 👈 PENTING: Mengizinkan akses dari luar container (0.0.0.0)
    port: 3000,      // Menyamakan port dengan docker-compose
    watch: {
      usePolling: true // 👈 PENTING: Agar hot-reload tetap jalan di Docker
    }
  }
})
