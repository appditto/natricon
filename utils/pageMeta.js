export function usePageMeta({ title, description, image, url }) {
  const themeColor = "#FFFFFF"
  useHead({
    title,
    meta: [
      { name: "description", content: description },
      // Google / Search Engine Tags
      { itemprop: "name", content: title },
      { itemprop: "description", content: description },
      { itemprop: "image", content: image },
      // Facebook Meta Tags
      { property: "og:url", content: url },
      { property: "og:type", content: "website" },
      { property: "og:title", content: title },
      { property: "og:description", content: description },
      { property: "og:image", content: image },
      // Twitter Meta Tags
      { name: "twitter:card", content: "summary_large_image" },
      { name: "twitter:title", content: title },
      { name: "twitter:description", content: description },
      { name: "twitter:image", content: image },
      // Theme
      { name: "theme-color", content: themeColor },
      // Windows 8 IE 10
      { name: "msapplication-TileColor", content: themeColor },
      // Windows 8.1 + IE11 and above
      { name: "apple-mobile-web-app-status-bar-style", content: themeColor }
    ],
    link: [
      { rel: "canonical", href: url }
    ]
  })
}
