---
title: 'Corrigir miniatura de imagem do carrossel'
type: 'bugfix'
created: '2026-11-15'
status: 'done'
baseline_commit: 'b909ba012b96d96496e9b0028028c441218ac863'
context: ['docs/wiki/guias-api/historico-botoes-mistos.md']
---

# Corrigir miniatura de imagem do carrossel

<frozen-after-approval reason="human-owned intent">

## Intent

**Problem:** A imagem aparece com area cinza sobrando no cartao. As dimensoes originais ja sao enviadas, mas o gerador pode retornar PNG/WebP sem conversao no campo JPEGThumbnail. A causa visual ainda precisa ser validada com novo envio.

**Approach:** Garantir uma miniatura JPEG valida no caminho do carrossel, mantendo proporcao e metadados originais. Nao cortar a arte automaticamente; comparar a renderizacao apos a correcao.

## Boundaries & Constraints

**Always:** Preservar proporcao, imagem original enviada, botoes mistos e arquivos pendentes. Limitar a mudanca ao preparo da miniatura do carrossel.

**Ask First:** Cortar a arte, alterar o contrato publico ou publicar em producao.

**Never:** Alterar o transporte de mensagens ou reutilizar experimentos HSM.

## I/O & Edge-Case Matrix

| Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----------|--------------|---------------------------|----------------|
| PNG pequeno | Arquivo abaixo de 32 KiB | Miniatura realmente JPEG, mesma proporcao | Erro explicito se nao decodificar |
| JPEG ou WebP | Imagem valida | JPEG com lado maior de ate 600 pixels | Erro explicito se nao decodificar |
| Transparencia | PNG transparente | Fundo uniforme na miniatura JPEG | Sem alteracao do arquivo original |
| Proporcao extrema | Imagem muito estreita | Dimensoes de pelo menos um pixel | Sem panic |
| Imagem invalida | Bytes nao decodificaveis | Nenhuma miniatura com formato incorreto e envio interrompido | Erro com indice do cartao |

</frozen-after-approval>

## Code Map

- `pkg/sendMessage/service/send_service.go` -- resizeThumbnail permite passthrough; SendCarousel utiliza seu resultado em JPEGThumbnail.
- `pkg/sendMessage/service/image_dimensions_test.go` -- verificacoes existentes de dimensoes originais.

## Tasks & Acceptance

**Execution:**
- [x] `pkg/sendMessage/service/send_service.go` -- criar preparo JPEG dedicado ao carrossel, antes do upload, e preservar dimensoes originais.
- [x] `pkg/sendMessage/service/carousel_thumbnail_test.go` -- verificar formato JPEG, proporcao, transparencia, dimensoes extremas e erro de decodificacao.
- [x] `docs/wiki/guias-api/historico-botoes-mistos.md` -- registrar correcao e distinguir testes automaticos de validacao visual pendente.

**Acceptance Criteria:**
- Given imagem valida, when montar card, then JPEGThumbnail possui bytes JPEG e proporcao coerente com a imagem original.
- Given outros endpoints, when enviar imagem, then mantem seu comportamento atual.
- Given envio real de teste apos a mudanca, when visualizar no celular e Web, then comparar espaco cinza com o exemplo anterior; nao declarar resolucao visual sem essa verificacao.

## Spec Change Log

## Design Notes

O retorno antecipado de resizeThumbnail devolve o arquivo original quando pequeno. Isso viola o formato indicado pelo campo JPEGThumbnail para arquivos PNG/WebP. Corrigir esse defeito e uma tentativa fundamentada, mas nao demonstra que a faixa cinza seja causada por ele. Margens que fazem parte da arte original permanecem.

## Verification

**Commands:**
- `go test ./pkg/sendMessage/service` -- testes do pacote passam.
- `git diff --check` -- nenhuma inconsistência de whitespace.

**Manual checks:**
- Novo envio autorizado pelo usuario para comparar no celular e Web, com a mesma imagem de origem; se persistir, inspecionar o arquivo original e sua transparencia.




