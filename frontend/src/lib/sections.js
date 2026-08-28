// Central description of every dashboard section. `ListView` is generic and
// driven entirely by the `accessors` here, so adding a section is data-only.

const src = (i) => i.source || i.scope || ''
const path = (i) => i.path || i.sourcePath || i.sourceFile || ''

export const SECTIONS = [
  {
    id: 'overview',
    label: 'Overview',
    icon: 'grid',
    component: 'Overview',
  },
  {
    id: 'plugins',
    label: 'Plugins',
    icon: 'plug',
    endpoint: '/api/plugins',
    accessors: {
      title: (i) => i.name,
      subtitle: (i) => i.description,
      badges: (i) => [
        i.version && { text: `v${i.version}`, kind: 'accent' },
        i.enabled ? { text: 'enabled' } : { text: 'disabled', muted: true },
        i.marketplace && { text: i.marketplace },
      ],
      meta: (i) => {
        const c = i.components || {}
        return [
          c.skills && `${c.skills} skills`,
          c.agents && `${c.agents} agents`,
          c.commands && `${c.commands} commands`,
          c.mcp && `${c.mcp} MCP`,
          c.hooks && `${c.hooks} hooks`,
        ].filter(Boolean)
      },
      path: (i) => i.installPath,
    },
  },
  {
    id: 'marketplaces',
    label: 'Marketplaces',
    icon: 'store',
    endpoint: '/api/marketplaces',
    accessors: {
      title: (i) => i.name,
      subtitle: (i) => i.repo || i.url,
      badges: (i) => [
        i.sourceType && { text: i.sourceType, kind: 'accent' },
        i.pluginNames && { text: `${i.pluginNames.length} plugins` },
      ],
      path,
    },
  },
  {
    id: 'skills',
    label: 'Skills',
    icon: 'sparkle',
    endpoint: '/api/skills',
    scopes: ['plugin', 'user', 'project'],
    accessors: {
      title: (i) => i.name,
      subtitle: (i) => i.description,
      badges: (i) => [sourceBadge(src(i))],
      path,
    },
  },
  {
    id: 'agents',
    label: 'Agents',
    icon: 'robot',
    endpoint: '/api/agents',
    accessors: {
      title: (i) => i.name,
      subtitle: (i) => i.description,
      badges: (i) => [
        sourceBadge(src(i)),
        i.model && { text: i.model },
      ],
      meta: (i) => (i.tools ? [i.tools] : []),
      path,
    },
  },
  {
    id: 'commands',
    label: 'Commands',
    icon: 'terminal',
    endpoint: '/api/commands',
    accessors: {
      title: (i) => '/' + i.name,
      subtitle: (i) => i.description,
      badges: (i) => [sourceBadge(src(i))],
      path,
    },
  },
  {
    id: 'hooks',
    label: 'Hooks',
    icon: 'bolt',
    endpoint: '/api/hooks',
    accessors: {
      title: (i) => i.event + (i.matcher ? ` · ${i.matcher}` : ''),
      subtitle: (i) => i.command,
      subtitleMono: true,
      badges: (i) => [sourceBadge(src(i)), i.type && { text: i.type }],
      path,
    },
  },
  {
    id: 'mcp',
    label: 'MCP Servers',
    icon: 'server',
    endpoint: '/api/mcp',
    accessors: {
      title: (i) => i.name,
      subtitle: (i) => i.url || [i.command, ...(i.args || [])].join(' '),
      subtitleMono: true,
      badges: (i) => [
        i.transport && { text: i.transport, kind: 'accent' },
        { text: i.scope },
      ],
      path,
    },
  },
  {
    id: 'settings',
    label: 'Settings',
    icon: 'gear',
    component: 'Settings',
  },
  {
    id: 'projects',
    label: 'Projects',
    icon: 'folder',
    endpoint: '/api/projects',
    accessors: {
      title: (i) => i.path || i.id,
      subtitle: (i) => i.id,
      subtitleMono: true,
      badges: (i) => [
        { text: `${i.sessions} sessions`, kind: 'accent' },
        i.hasMemory && { text: 'memory' },
      ],
      meta: (i) => [
        formatBytes(i.totalBytes),
        i.lastModified && `updated ${formatDate(i.lastModified)}`,
      ].filter(Boolean),
      path: () => '',
    },
  },
]

export function sectionById(id) {
  return SECTIONS.find((s) => s.id === id) || SECTIONS[0]
}

function sourceBadge(s) {
  if (!s) return null
  if (s.startsWith('plugin:')) return { text: s.slice(7), kind: 'accent' }
  return { text: s }
}

export function formatBytes(n) {
  if (!n) return '0 B'
  const u = ['B', 'KB', 'MB', 'GB']
  let i = 0
  while (n >= 1024 && i < u.length - 1) {
    n /= 1024
    i++
  }
  return `${n.toFixed(i ? 1 : 0)} ${u[i]}`
}

export function formatDate(s) {
  try {
    return new Date(s).toLocaleDateString(undefined, {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    })
  } catch {
    return s
  }
}
