export default defineNuxtConfig({
  compatibilityDate: '2026-12-31',
  srcDir: '.',
  // server/ holds the Go API, which Nuxt must not scan for routes
  serverDir: 'nitro',
  app: {
    head: {
      title: 'natricon',
      htmlAttrs: { lang: 'en' },
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: 'Hash-based avatar generator' }
      ],
      link: [
        { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' },
        { rel: 'icon', sizes: '180x180', href: '/apple-touch-icon.png' },
        { rel: 'icon', sizes: '32x32', href: '/favicon-32x32.png' },
        { rel: 'icon', sizes: '16x16', href: '/favicon-16x16.png' },
        { rel: 'manifest', href: '/site.webmanifest' },
        { rel: 'stylesheet', href: 'https://use.typekit.net/ypc1kli.css' },
        // Mono Font
        {
          rel: 'stylesheet',
          href: 'https://fonts.googleapis.com/css2?family=Space+Mono:wght@400;700&display=swap'
        }
      ]
    }
  },
  css: ['~/assets/css/tailwind.css', '~/assets/css/main.css'],
  // CommonJS without named exports that Node can detect
  build: { transpile: ['blakejs'] },
  postcss: {
    plugins: {
      tailwindcss: {},
      autoprefixer: {}
    }
  }
})
