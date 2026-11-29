# Envio misto: limite confirmado e ponto ainda não resolvido

Data: 2026-11-13. Branch: `fix/mixed-url-reply-buttons`.

## Resultado

O requisito continua sendo uma única mensagem com botões URL e reply, funcionando no celular e no WhatsApp Web. Esse requisito ainda não foi atendido. Nenhuma alteração desta investigação foi instalada na stage, nenhuma mensagem foi enviada e nenhuma operação comercial foi executada.

O binário estável restaurado permanece como referência operacional. Não integrar a implementação experimental à `main-expertsa` nem documentá-la como suporte aprovado.

## Verificação reproduzível do receptor

O harness `verify-public-web-parser.cjs` executa funções extraídas dos assets públicos do WhatsApp Web, conferindo os hashes registrados em `public-web-parser-sources.json` antes da execução. Na repetição desta investigação retornou:

```json
{"nativeMixedRejected":true,"hydratedMixedAccepted":true,"relayWithoutHsmRejected":true,"relayWithHsmParsed":true,"parsedButtons":3,"source":"public WhatsApp Web assets","limitation":"server forwarding/admission and visual rendering not tested"}
```

Isso demonstra uma restrição do parser examinado, não uma impossibilidade universal do WhatsApp:

- NativeFlow rejeita a mistura de quick_reply com CTA.
- Hydrated template admite a mistura na estrutura dos botões.
- No contexto de recebimento relay, o parser de template exige `verifiedHsmEnvelope`, derivado de um filho `hsm` na stanza recebida.
- O teste não comprova que um dispositivo vinculado possa solicitar esse envelope ao servidor, nem testa entrega ou renderização visual.

A experiência anterior com solicitação HSM foi retirada após o incidente registrado em `incidente-e-rollback.md`. Não repetir esse transporte na conta conectada.

## Verificação do emissor

O [criador de stanza de envio comum do Web](https://github.com/vinikjkkj/wa-diff/blob/0b2833ac2b7764f7dc6577532ce4e90af6656ff2/files/WAWebSendMsgCreateFanoutStanza.js) não inclui a montagem de um filho raiz `hsm`. Essa observação é limitada ao caminho inspecionado; não estabelece uma regra para todos os produtos comerciais da Meta.

Existe um [fluxo separado para criar campanhas comerciais](https://github.com/vinikjkkj/wa-diff/blob/0b2833ac2b7764f7dc6577532ce4e90af6656ff2/files/WAWebCreateMarketingCampaignAction.js), com mutation `whatsapp_marketing_messages_create`, orçamento e identificadores comerciais. O código não demonstra que o envio comum de uma sessão Whatsmeow possa usar esse fluxo ou obter o envelope exigido. Não equivale a trocar parâmetros de `/send/button`. Nenhuma campanha foi criada e nenhuma credencial comercial foi obtida.

As fontes desse snapshot são uma extração pública de terceiros do código do Web. A evidência executada do receptor usa os assets oficiais e hashes registrados; as referências do emissor servem para delimitar o caminho inspecionado.

## Critério para retomar a implementação

Falta uma referência verificável de **envio** que produza uma mensagem mista admitida pelo servidor e compatível com o Web no canal de dispositivo vinculado usado aqui. Uma estrutura protobuf válida, retorno `success`, receipt de dispositivo ou aprovação isolada do parser não satisfazem esse critério.

Sem essa referência, variar wrappers, versões ou marcadores comerciais repetiria experimentos sem evidência de entrega. Uma eventual integração com outro provedor comercial exigiria investigação e escopo próprios; ela não foi implementada nem presumida como necessária ou disponível para esta conta.

Os caminhos puros já validados de reply, URL, Pix e lista não foram modificados. Também não foram implementadas as alternativas rejeitadas de dividir mensagens ou transformar URLs em texto.
