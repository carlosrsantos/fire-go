// O conteúdo vem do codec Go. Formatar apenas os separadores entre tokens.
export function formatJSON(text: string): string {
  const tokens = text.match(/"(?:[^"\\]|\\[\s\S])*"|[{}\[\],:]|[^\s{}\[\],:"]+/g) ?? []
  const lines: string[] = []
  let line = ''
  let depth = 0
  const write = () => {
    lines.push('  '.repeat(depth) + line)
    line = ''
  }
  for (let i = 0; i < tokens.length; i++) {
    const token = tokens[i]
    if (token === '{' || token === '[') {
      line += token
      const close = token === '{' ? '}' : ']'
      if (tokens[i + 1] === close) {
        line += close
        i++
      } else {
        write()
        depth++
      }
    } else if (token === '}' || token === ']') {
      if (line) write()
      depth--
      line = token
    } else if (token === ',') {
      line += ','
      write()
    } else {
      line += token === ':' ? ': ' : token
    }
  }
  if (line) write()
  return lines.join('\n')
}
