# 📄⇆️📎 CSV ↔ JSON Converter

Uma ferramenta simples, rápida e sem frescura para converter arquivos CSV em JSON e vice-versa — com histórico de conversões.

Ferramentas online que encontrei ou eram lentas, cheias de propaganda, tinham limite de linhas ou simplesmente não salvavam o histórico. Resolvi construir a minha própria do jeito certo.

## ✨ Funcionalidades

- 🔄 Conversão bírecional: **CSV → JSON** e **JSON → CSV**
- 🗃️ Histórico de conversões salvo em banco de dados (SQLite)
- 🔍 Consulta, recuperação e exclusão de conversões anteriores
- ⚡ Backend em **Go** — leve, rápido e sem dependências pesadas
- 🌐 API REST com CORS configurado
- 📊 Shutdown gracioso do servidor

## 🛠️ Tecnologias

| Camada | Tecnologia |
|--------|-----------|
| Backend | Go (net/http nativo) |
| Banco de dados | SQLite |
| Frontend | HTML/CSS/JS puro |
| Logging | slog (Go stdlib) |

## 🚀 Rodando localmente

### Pré-requisitos

- [Go 1.22+](https://golang.org/dl/)

### Backend

```bash
git clone https://github.com/buckgustavo/CSV2JSON.git
cd CSV2JSON/backend

go mod tidy
go run main.go
```

Servidor rodando em: [http://localhost:8080](http://localhost:8080)

### Frontend

Abra o arquivo `frontend/index.html` diretamente no navegador ou sirva com qualquer servidor estático.

## 📝 Endpoints da API

| Método | Rota | Descrição |
|--------|------|-----------|
| `POST` | `/api/convert/csv-to-json` | Converte CSV para JSON |
| `POST` | `/api/convert/json-to-csv` | Converte JSON para CSV |
| `GET` | `/api/history` | Lista histórico de conversões |
| `GET` | `/api/history/{id}` | Busca conversão por ID |
| `DELETE` | `/api/history/{id}` | Remove conversão por ID |
| `DELETE` | `/api/history` | Limpa todo o histórico |
| `GET` | `/health` | Health check |

## ⚙️ Variáveis de ambiente

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `PORT` | `8080` | Porta do servidor |
| `DB_PATH` | `converter.db` | Caminho do arquivo SQLite |

## ☁️ Deploy grátis no Render

1. Crie uma conta em [render.com](https://render.com)
2. Conecte este repositório
3. Configure:
   - **Root Directory:** `backend`
   - **Build Command:** `go build -o app ./...`
   - **Start Command:** `./app`
4. Deploy! 🚀

## 💡 Por que construí isso?

Precisava converter arquivos CSV para JSON com frequência em projetos de integração de sistemas. As ferramentas online que encontrei ou tinham limite de linhas, eram lentas, ou simplesmente não funcionavam bem com arquivos maiores. Decidi criar uma API em Go — rápida, confiável e com histórico persistido.

## 📄 Licença

MIT — use, modifique e distribua à vontade.
