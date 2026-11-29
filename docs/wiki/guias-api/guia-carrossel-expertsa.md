# Guia completo de uso do carrossel — Evolution Go ExpertSA

Contrato conferido no código deste checkout em **17/11/2026**. Os exemplos são modelos de integração; nenhum envio foi realizado para produzir este guia. O comportamento descrito depende de a implantação utilizar esta implementação.

## 1. Endpoint e autenticação

```http
POST /send/carousel
Content-Type: application/json
apikey: SUA_CHAVE_DA_INSTANCIA
```

Use a base da sua instalação, por exemplo `http://localhost:4000`. A chave identifica a instância remetente, que precisa estar pareada e conectada. Não acrescente o nome da instância ao caminho. Cada requisição envia uma mensagem para um destinatário, contendo os cards na ordem informada.

## 2. O que é obrigatório, opcional ou recomendado?

**Obrigatório validado** significa que a API rejeita a ausência, o tipo incorreto ou o valor vazio nas validações indicadas. **Opcional** significa que o campo pode ser omitido no contrato atual. **Recomendado** é uma orientação de uso, sem garantia de validação pelo servidor ou de renderização em todas as versões do WhatsApp.

O handler exige `number` e pelo menos um item em `cards`. Ele não exige individualmente imagem, título, texto, rodapé ou botões. Isso não torna um card vazio útil ou garante sua exibição. Para um carrossel visual, use **dois ou mais cards**, cada um com imagem válida e texto. Acrescente botões quando houver uma ação para o destinatário.

### Campos da mensagem

| Campo | Tipo JSON | Obrigatoriedade e padrão | Uso |
|---|---|---|---|
| `number` | string | Obrigatório, não vazio | Destinatário com DDI e DDD, como `5511999999999`, ou JID completo. Para grupo: `120363000000000000@g.us`. Use uma string, não array. |
| `cards` | array de objetos | Obrigatório, ao menos 1 item | Cards do carrossel. Use 2 ou mais para uma apresentação com vários cards. |
| `body` | string | Opcional; omitido não adiciona texto geral | Texto principal da mensagem, separado dos textos dos cards. |
| `footer` | string | Opcional | Rodapé geral da mensagem. Pode ser omitido ou vazio. |
| `id` | string | Opcional; gerado quando vazio | Identificador da mensagem inteira. Prefira omitir. Se informar, use um novo por envio; não há promessa de idempotência por reutilização. |
| `delay` | inteiro de 32 bits | Opcional; padrão `0` | Espera em milissegundos antes do envio. Positivo também aciona presença de digitação no fluxo comum. Não é agendamento; use valores não negativos. |
| `formatJid` | boolean | Opcional; padrão inicial `true` | Normalização do destinatário. Prefira omitir: o carrossel não repassa esse campo ao envio comum, portanto `false` não desativa toda a validação posterior. |
| `quoted` | objeto | Opcional | Referência a uma mensagem anterior; detalhes abaixo. |

O contrato do carrossel não possui `mentionAll`, `mentionedJid`, `title` geral ou `imageUrl` geral. Coloque a mídia em `cards[].header`. Não dependa de campos adicionais enviados no JSON.

### Campos de cada card

| Campo | Tipo JSON | Regra atual | Uso |
|---|---|---|---|
| `header` | objeto | Não exigido individualmente; recomendado | Agrupa título, subtítulo e mídia. O serviço sempre constrói um cabeçalho, mesmo se omitido no JSON. |
| `header.title` | string | Opcional | Título do card. |
| `header.subtitle` | string | Opcional | Subtítulo do cabeçalho. A apresentação depende do cliente. |
| `header.imageUrl` | string | Opcional; recomendado para card com imagem | URL direta de imagem que o servidor consiga baixar. Alternativa a `imageFile`. |
| `header.imageFile` | string | Opcional | Conteúdo da imagem em base64 puro ou data URI. Não é caminho de arquivo e não é upload multipart. |
| `header.videoUrl` | string | Opcional; caminho implementado | URL de vídeo; só utilizada quando não há `imageFile` nem `imageUrl`. Compatibilidade visual precisa de teste. |
| `body` | objeto | Não exigido individualmente; recomendado | Agrupa o texto do card. O serviço sempre constrói o corpo. |
| `body.text` | string | Não vazio recomendado; sem validação individual | Descrição daquele card. `body` do card é um objeto, diferente de `body` geral, que é uma string. |
| `footer` | string | Opcional | Rodapé exclusivo do card. |
| `buttons` | array de objetos | Opcional | Ações daquele card. Pode ser omitido; não há validação local de quantidade mínima ou máxima. |

### Campos de citação

```json
{
  "quoted": {
    "messageId": "ID_DA_MENSAGEM_ANTERIOR",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```

Este é um fragmento para adicionar ao payload. `quoted.messageId` identifica a mensagem citada; sem ele, não há referência útil. `quoted.participant` identifica o autor, especialmente em grupos. A estrutura aceita sua omissão; forneça um JID válido quando necessário. A exibição da citação depende do contexto da conversa e do cliente.

## 3. Botões: campos e tipos

O objeto do botão do carrossel possui somente `type`, `displayText`, `id` e `copyCode`. Não reutilize automaticamente o contrato de `/send/button`.

| Campo | Tipo | Regra |
|---|---|---|
| `type` | string | Opcional tecnicamente; use explicitamente `REPLY`, `URL`, `CALL` ou `COPY`. Há conversão para maiúsculas. |
| `displayText` | string | Necessário para um rótulo útil; não há validação individual de vazio. |
| `id` | string | Necessário para a ação em `REPLY`, `URL` e `CALL`, com significado diferente por tipo. Não é utilizado pela ação `COPY`. |
| `copyCode` | string | Necessário para o conteúdo a copiar em `COPY`. Não há fallback para `id`; ignorado nos demais tipos. |

| Tipo | Ação | Preencha | Exemplo de objeto |
|---|---|---|---|
| `REPLY` | Envia resposta rápida | `displayText` e `id` identificador | `{"type":"REPLY","displayText":"Quero este plano","id":"plano_basico_interesse"}` |
| `URL` | Abre link | `displayText` e **`id` com a URL** | `{"type":"URL","displayText":"Ver detalhes","id":"https://example.com/plano"}` |
| `CALL` | Inicia ligação | `displayText` e **`id` com o telefone** | `{"type":"CALL","displayText":"Ligar","id":"+5511999999999"}` |
| `COPY` | Copia conteúdo | `displayText` e **`copyCode`** | `{"type":"COPY","displayText":"Copiar cupom","copyCode":"PROMO10"}` |

Pontos importantes:

- `reply`, `Reply` e `REPLY` seguem o mesmo mapeamento. Não inclua espaços em volta do tipo.
- Tipo ausente, vazio ou desconhecido cai no caminho de resposta rápida. Informe tipos conhecidos; esse fallback não implementa novas ações.
- **PIX não é implementado como tipo de botão de carrossel.** Um `COPY` pode copiar uma string, mas não cria uma interface de pagamento Pix.
- Campos como `url`, `phoneNumber` ou `text` no botão não substituem `id`, `copyCode` ou `displayText`.
- Use IDs de resposta distintos por card e ação para identificar a escolha sem depender da posição visual.
- Tipos diferentes podem ser combinados no mesmo card. O histórico local registra validação de carrossel com ações mistas no celular e no WhatsApp Web; isso não comprova todas as combinações em todos os clientes.
- **Limitação de escape:** os parâmetros internos dos botões são montados por interpolação de strings. Aspas duplas, barras invertidas e quebras de linha nos valores podem invalidar o JSON interno, mesmo quando o payload HTTP é JSON válido. Até esse builder ser corrigido, evite esses caracteres nos valores dos botões. Essa observação se refere aos campos dos botões, não a uma proibição geral de formatação no texto da mensagem.

## 4. Imagens e vídeos

### Prioridade das fontes

Em cada card, a ordem é **`imageFile` → `imageUrl` → `videoUrl`**. Informe apenas uma fonte para evitar ambiguidades. Se o campo prioritário estiver preenchido e falhar, o serviço retorna erro; não tenta automaticamente a fonte seguinte.

### Imagem por URL

```json
{"header":{"imageUrl":"https://example.com/imagens/produto.jpg"}}
```

A URL deve entregar os bytes de uma imagem, não uma página HTML ou visualizador. O download é feito pelo servidor, sem headers personalizados de autenticação. URLs assinadas podem funcionar enquanto válidas e acessíveis. No caminho de imagem, status HTTP final a partir de `300` é tratado como falha; o cliente HTTP pode seguir redirecionamentos antes disso.

### Imagem em base64

```json
{"header":{"imageFile":"BASE64_COMPLETO_DA_IMAGEM"}}
```

Ou:

```json
{"header":{"imageFile":"data:image/png;base64,BASE64_COMPLETO_DA_IMAGEM"}}
```

Os textos `BASE64_COMPLETO_DA_IMAGEM` são marcadores e devem ser substituídos. O decoder aceita base64 padrão, com ou sem padding `=`; não há decoder específico de base64 URL-safe. A imagem precisa ser decodificável. O tipo real é determinado pelos bytes, e não apenas pelo prefixo da data URI. Base64 aumenta o tamanho do JSON em aproximadamente um terço.

### Tratamento da imagem

- O servidor gera uma miniatura **JPEG** automaticamente, inclusive quando a origem é PNG ou WebP decodificável.
- A miniatura preserva a proporção, limita o maior lado a 600 pixels e compõe transparência sobre branco.
- O arquivo original é enviado separadamente, preservando os bytes e com dimensões extraídas da imagem original. O limite de 600 pixels é da miniatura, não da imagem original.
- Use JPEG ou PNG como ponto de partida simples e confira o resultado nos clientes de destino. Não envie SVG, PDF ou HTML como se fossem imagem raster.
- O código não impõe uma proporção única nem estabelece um tamanho máximo específico do carrossel em bytes. Isso não significa ausência de limites no proxy, servidor, upload ou WhatsApp.
- Mantenha proporções semelhantes entre os cards e elementos importantes afastados das bordas. O histórico local registra diferenças de escala, recorte e espaço vazio entre clientes; a miniatura não garante eliminação dessas diferenças.

### Vídeo

`header.videoUrl` possui download e upload implementados, com MIME de saída declarado como `video/mp4`. Use uma origem MP4 compatível e teste entrega e reprodução. Esse caminho não tem o mesmo tratamento de miniatura de imagem e não verifica explicitamente o status HTTP como o caminho de imagem. Não interprete a existência do campo como comprovação de equivalência visual com cards de imagem.

Se uma mídia informada não puder ser anexada, o serviço interrompe a construção e não envia o carrossel. Uploads de cards anteriores podem já ter ocorrido, mas não representam envio parcial dos cards como mensagens separadas.

## 5. Exemplo recomendado para começar

Este exemplo usa dois cards, imagens e respostas rápidas. Troque número e URLs por valores reais acessíveis ao servidor.

```json
{
  "number": "5511999999999",
  "body": "Conheça nossos planos e escolha uma opção:",
  "cards": [
    {
      "header": {
        "title": "Plano Essencial",
        "imageUrl": "https://example.com/imagens/essencial.jpg"
      },
      "body": {"text": "Os recursos essenciais para começar."},
      "buttons": [
        {"type": "REPLY", "displayText": "Quero o Essencial", "id": "plano_essencial"}
      ]
    },
    {
      "header": {
        "title": "Plano Completo",
        "imageUrl": "https://example.com/imagens/completo.jpg"
      },
      "body": {"text": "Mais recursos e acompanhamento da equipe."},
      "buttons": [
        {"type": "REPLY", "displayText": "Quero o Completo", "id": "plano_completo"}
      ]
    }
  ]
}
```

## 6. Exemplo com campos opcionais e ações mistas

`id` e `quoted` foram omitidos porque dependem de identificadores reais. Todos os botões abaixo mostram o contrato; teste a quantidade e a combinação desejadas nos seus clientes.

```json
{
  "number": "5511999999999",
  "body": "Confira as opções da semana.",
  "footer": "Equipe comercial",
  "delay": 1000,
  "cards": [
    {
      "header": {
        "title": "Consultoria",
        "subtitle": "Atendimento individual",
        "imageUrl": "https://example.com/imagens/consultoria.jpg"
      },
      "body": {"text": "Receba orientação para o seu projeto."},
      "footer": "Consulte a disponibilidade",
      "buttons": [
        {"type": "REPLY", "displayText": "Tenho interesse", "id": "consultoria_interesse"},
        {"type": "URL", "displayText": "Ver detalhes", "id": "https://example.com/consultoria"}
      ]
    },
    {
      "header": {
        "title": "Suporte",
        "imageUrl": "https://example.com/imagens/suporte.jpg"
      },
      "body": {"text": "Fale com a equipe ou copie o cupom de atendimento."},
      "buttons": [
        {"type": "CALL", "displayText": "Ligar", "id": "+5511999999999"},
        {"type": "COPY", "displayText": "Copiar cupom", "copyCode": "SUPORTE10"}
      ]
    }
  ]
}
```

## 7. Como enviar

Salve um dos payloads completos como `carrossel.json`, em UTF-8, com os valores reais. JSON não aceita comentários nem vírgula após o último item.

### Bash / WSL

```bash
export BASE_URL='http://localhost:4000'
export INSTANCE_API_KEY='SUA_CHAVE_DA_INSTANCIA'
curl --fail-with-body --request POST "$BASE_URL/send/carousel" \
  --header "apikey: $INSTANCE_API_KEY" \
  --header 'Content-Type: application/json' \
  --data-binary '@carrossel.json'
```

### PowerShell

```powershell
$carouselBaseUrl = 'http://localhost:4000'
$carouselApiKey = 'SUA_CHAVE_DA_INSTANCIA'
$carouselHeaders = @{ apikey = $carouselApiKey }
Invoke-RestMethod -Method Post -Uri "$carouselBaseUrl/send/carousel" -Headers $carouselHeaders -ContentType 'application/json; charset=utf-8' -InFile '.\carrossel.json'
```

### JavaScript / Node.js com fetch

```javascript
import { readFile } from 'node:fs/promises';

const baseUrl = process.env.BASE_URL || 'http://localhost:4000';
const apiKey = process.env.INSTANCE_API_KEY;
if (!apiKey) throw new Error('Defina INSTANCE_API_KEY');
const payload = JSON.parse(await readFile('carrossel.json', 'utf8'));
const response = await fetch(`${baseUrl}/send/carousel`, {
  method: 'POST',
  headers: { apikey: apiKey, 'Content-Type': 'application/json' },
  body: JSON.stringify(payload)
});
const result = await response.json();
if (!response.ok) throw new Error(JSON.stringify(result));
console.log(result);
```

## 8. Resposta HTTP e erros

No sucesso, o handler retorna HTTP `200`, com `message: "success"` e `data` contendo o resultado do envio. `data` é um `MessageSendStruct`, com propriedades Go exportadas `Info`, `Message` e `MessageContextInfo`; não suponha um contrato simplificado como `data.messageId`. A serialização dos objetos aninhados depende dos tipos usados pelo projeto. Consulte a resposta real da sua versão para persistir o identificador.

**Sucesso HTTP não comprova leitura nem renderização em todos os dispositivos.** Valide a chegada e a apresentação no WhatsApp de destino.

| HTTP | Condição | Resposta ou detalhe |
|---|---|---|
| `401` | Chave ausente ou inválida | `{"error":"not authorized"}` |
| `400` | JSON inválido | O middleware pode retornar `{"error":"Invalid JSON format"}`. Erros de binding também retornam `error`. |
| `400` | `number` ausente ou vazio | `phone number is required` no handler; o middleware pode antecipar com `number is required and cannot be empty`. |
| `400` | Número malformado | O middleware pode retornar `Invalid number format: ...`. |
| `400` | `cards` ausente ou vazio | `{"error":"at least one card is required"}` |
| `400` | Tipo JSON incompatível | Por exemplo, string em `cards`, array em `number` ou decimal em `delay`; erro de binding. |
| `500` | Conexão, validação posterior ou envio falhou | `{"error":"..."}` com o erro do serviço. Nem todo erro de entrada chega como `400`. |
| `500` | Imagem indecodificável | Erro de miniatura com índice do cartão, contado a partir de 1. |
| `500` | Download, base64 ou upload de mídia falhou | Pode retornar `falha ao baixar ou enviar a mídia do cartão N do carrossel`. |

Não envie o corpo JSON `null`: o handler usa ponteiro sem proteção explícita para esse caso. Essa entrada não possui uma resposta de validação confiável no contrato atual.

## 9. Como receber a escolha do usuário

Use `REPLY` para iniciar automações a partir da escolha. Quando o WhatsApp devolve uma resposta interativa, o projeto a transforma no evento `ButtonClick`. Habilite `BUTTON_CLICK` ou `MESSAGE` na assinatura da instância e configure o canal de recebimento.

Exemplo ilustrativo de resposta rápida, com alguns campos do envelope:

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "plano_essencial",
    "buttonText": "Quero o Essencial",
    "type": "native_flow_response",
    "phone": "5511999999999@s.whatsapp.net",
    "jid": "5511999999999@s.whatsapp.net",
    "messageId": "ID_DA_RESPOSTA",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1794900000,
    "extraData": {
      "buttonId": "plano_essencial",
      "buttonText": "Quero o Essencial",
      "type": "native_flow_response",
      "name": "quick_reply",
      "paramsJSON": "{\"id\":\"plano_essencial\",\"display_text\":\"Quero o Essencial\"}"
    }
  },
  "instanceId": "ID_DA_INSTANCIA",
  "instanceName": "NOME_DA_INSTANCIA",
  "instanceToken": "TOKEN_DA_INSTANCIA"
}
```

O envelope também inclui `pushName` quando fornecido pelo fluxo. O código preenche `phone` e `jid` a partir do mesmo valor de remetente; **não assuma que `phone` contém somente dígitos**. `messageId` identifica a mensagem de resposta, não necessariamente o carrossel enviado. `extraData` guarda os dados extraídos da resposta nativa.

Faça o roteamento por `buttonId` e use IDs distintos, como `plano_essencial` e `plano_completo`. Não há índice do card exposto explicitamente por esse evento. Abrir URL, iniciar ligação ou copiar conteúdo não garante uma resposta de mensagem ao remetente: **não conte com webhook de clique para todas as ações CTA**. A emissão depende de o cliente enviar uma resposta que o servidor consiga detectar.

## 10. Limites, compatibilidade e diagnóstico

| Pergunta | Resposta para esta implementação |
|---|---|
| Precisa de dois cards? | O handler aceita 1; use 2 ou mais para uma apresentação de vários cards. A afirmação antiga de mínimo 2 como validação HTTP não corresponde ao código. |
| Qual o máximo de cards e botões? | Não há limite numérico explícito no handler/builder. Isso não garante aceitação ou exibição de quantidades arbitrárias pelo WhatsApp. |
| Qual o limite de caracteres? | Este caminho não valida limites específicos para os textos de cards ou botões. Use conteúdo conciso e teste; não confunda ausência de validação com suporte ilimitado. |
| Todos os cards precisam de imagem? | Não é obrigação validada pelo servidor. Imagem válida em todos os cards é a recomendação para o cenário visual documentado; também existe caminho de vídeo. |
| Rodapé é obrigatório? | Não. Tanto o geral quanto o de cada card são opcionais. |
| Pode omitir botões? | Sim no contrato. A apresentação de cards sem ações deve ser conferida nos clientes usados. |
| Pode usar mídia local? | Envie os bytes da imagem em `imageFile`, codificados em base64. Um caminho como `C:\fotos\produto.jpg` não é uma fonte válida para esse campo. |
| Funciona no celular e Web? | O histórico local registra carrossel misto validado em celular e Web. Não há matriz completa de versões ou comprovação de todas as variantes em Android, iOS e Desktop. |
| Preciso enviar campos internos de protocolo? | Não. A implementação monta os envelopes e contextos necessários internamente. Use os campos HTTP deste guia. |

Se não funcionar, confira nesta ordem:

1. Chave da instância, conexão e destinatário correto.
2. Status e corpo da resposta HTTP.
3. Acesso à imagem a partir do servidor e conteúdo realmente decodificável.
4. Dois cards com imagens simples e respostas rápidas, usando o exemplo inicial.
5. Campos dos botões: `displayText`, `id` por tipo e `copyCode` para cópia.
6. Caracteres que possam quebrar o JSON interno dos botões.
7. Comparação da mesma mensagem no celular e Web; diferencie falha de entrega de problema visual.
8. Para automações, assinatura de eventos e chegada de resposta `REPLY` ao canal configurado.

## 11. Fontes locais e manutenção

- [Estruturas, mídias, botões e envio](../../../pkg/sendMessage/service/send_service.go): `CarouselStruct`, `CarouselCardStruct`, `CarouselButtonStruct`, `SendCarousel`, `SendMessage`, `carouselJPEGThumbnail` e `decodeCarouselImageFile`.
- [Validação HTTP](../../../pkg/sendMessage/handler/send_handler.go): `SendCarousel`.
- [Normalização do destinatário](../../../pkg/middleware/jid_validation_middleware.go): `ValidateNumberFieldWithFormatJid`.
- [Autenticação](../../../pkg/middleware/auth_middleware.go): `Auth`.
- [Eventos de resposta](../../../pkg/whatsmeow/service/whatsmeow.go): detecção de respostas interativas e emissão de `ButtonClick`.
- [Histórico de testes e apresentação de imagens](historico-botoes-mistos.md).
- [Guia geral de botões e listas](guia-botoes-expertsa.md).

Este guia detalha o contrato local. Não importa automaticamente regras da API oficial de templates da Meta para este transporte. Ao alterar o builder, atualize os campos, limitações e exemplos aqui documentados.
