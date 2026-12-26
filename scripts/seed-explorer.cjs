const host = process.env.FIRESTORE_EMULATOR_HOST
const project = 'demo-firego'
if (host !== '127.0.0.1:8080') {
  console.error('Defina FIRESTORE_EMULATOR_HOST como 127.0.0.1:8080 para preparar os dados locais.')
  process.exit(1)
}

const resource = 'projects/' + project + '/databases/(default)/documents'
const api = 'http://' + host + '/v1/' + resource
const writes = []
function set(path, fields) {
  writes.push({ update: { name: resource + '/' + path, fields } })
}
const str = stringValue => ({ stringValue })
for (let i = 1; i <= 51; i++) {
  const id = 'doc-' + String(i).padStart(3, '0')
  set('explorador/' + id, i === 1 ? {
    nome: str('Documento com tipos nativos'),
    inteiroExato: { integerValue: '9007199254740993' },
    inteiro: { integerValue: '42' },
    double: { doubleValue: 42 },
    data: { timestampValue: '2026-12-25T13:30:00.123456Z' },
    binario: { bytesValue: 'AQID' },
    ponto: { geoPointValue: { latitude: -23.55, longitude: -46.63 } },
    referencia: { referenceValue: resource + '/explorador/doc-002' },
    campos: { mapValue: { fields: { $timestamp: str('Chave literal') } } },
    itens: { arrayValue: { values: [str('exemplo'), { booleanValue: true }, { nullValue: null }] } }
  } : { nome: str('Documento ' + i), ordem: { integerValue: String(i) } })
}
set('explorador/doc-001/detalhes/filho', { status: str('Pai existente') })
set('explorador/pai-ausente/detalhes/filho', { status: str('Pai inexistente') })
writes.push({ delete: resource + '/explorador/pai-ausente' })

async function seed() {
  const result = await fetch(api + ':commit', {
    method: 'POST',
    redirect: 'error',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ writes })
  })
  if (!result.ok) throw new Error('O emulador respondeu HTTP ' + result.status + '.')
  console.log('Dados locais preparados em demo-firego: explorador/doc-001 a doc-051 e pai-ausente/detalhes/filho.')
}

seed().catch(error => {
  console.error(error.message)
  process.exitCode = 1
})
