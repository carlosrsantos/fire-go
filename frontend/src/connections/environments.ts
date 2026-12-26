const environments: Record<string, { label: string; color: string }> = {
  unclassified: { label: 'Não classificado', color: 'bg-slate-100 text-slate-700' },
  development: { label: 'Desenvolvimento', color: 'bg-green-100 text-green-800' },
  staging: { label: 'Homologação', color: 'bg-amber-100 text-amber-900' },
  production: { label: 'Produção', color: 'bg-red-100 text-red-800' }
}
const environment = (key: string) => environments[key] ?? environments.unclassified

export { environment, environments }
