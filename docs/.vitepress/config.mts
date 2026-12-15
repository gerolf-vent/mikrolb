import { defineConfig } from 'vitepress'

// Page frontmatter lives here, so the Markdown files stay plain GitHub Markdown
const frontmatter: Record<string, Record<string, unknown>> = {
  'index.md': {
    layout: 'home',
    hero: {
      name: 'MikroLB',
      text: 'Kubernetes LoadBalancer for MikroTik RouterOS',
      tagline: 'Allocate IPs from Kubernetes CRDs and program RouterOS automatically.',
      actions: [
        { theme: 'brand', text: 'Get Started', link: '/guide/getting-started' },
        { theme: 'alt', text: 'Installation', link: '/guide/installation' },
      ],
    },
    features: [
      {
        icon: '☸️',
        title: 'Kubernetes-native',
        details: 'Manage and introspect address pools and allocations via CRDs.',
      },
      {
        icon: '🔀',
        title: 'RouterOS support',
        details: 'Program load balancing and SNAT through the RouterOS v7 HTTP(S) REST API.',
      },
      {
        icon: '🛡️',
        title: 'Secure by default',
        details: 'Uses Kubernetes Secret-based configuration with optional custom CA support.',
      },
    ],
  },
  'reference/api.md': {
    outline: [2, 4],
  },
}

export default defineConfig({
  transformPageData(pageData) {
    Object.assign(pageData.frontmatter, frontmatter[pageData.relativePath])
  },
  title: 'MikroLB',
  description: 'Kubernetes LoadBalancer controller for MikroTik RouterOS',
  cleanUrls: true,
  themeConfig: {
    nav: [
      { text: 'Guide', link: '/guide/getting-started' },
      { text: 'Reference', link: '/reference/configuration' },
    ],
    sidebar: {
      '/guide/': [
        {
          text: 'Guide',
          items: [
            { text: 'Getting Started', link: '/guide/getting-started' },
            { text: 'Installation', link: '/guide/installation' },
            { text: 'IP Pools', link: '/guide/ip-pools' },
            { text: 'Services', link: '/guide/services' },
            { text: 'Debugging IPAllocations', link: '/guide/debugging-ipallocations' },
            { text: 'Upgrade', link: '/guide/upgrade' },
          ]
        }
      ],
      '/reference/': [
        {
          text: 'Reference',
          items: [
            { text: 'Configuration', link: '/reference/configuration' },
            { text: 'Annotations', link: '/reference/annotations' },
            { text: 'API', link: `/reference/api` },
          ]
        }
      ]
    },
    socialLinks: [{ icon: 'github', link: 'https://github.com/gerolf-vent/mikrolb' }]
  }
})
