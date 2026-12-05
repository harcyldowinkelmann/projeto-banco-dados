# Controle de suprimentos em UBS

Projeto da disciplina de Projetos de Banco de Dados da UFGD. Implementa a estrutura da aula 10 e as funcionalidades básicas das aulas 11 e 12: cadastro, visualização dos dados, integração entre frontend e backend e navegação entre as telas.

O backend é uma API em Go, com `net/http`, `database/sql` e o driver MySQL. O frontend usa Vue 3, TypeScript, Vite e Tailwind CSS 4. O MySQL roda no Docker e recebe a estrutura e os dados fictícios do script fornecido no trabalho.

## Pré-requisitos

- Go 1.23 ou superior.
- Node.js 22.12 ou superior e npm.
- Docker Desktop com o serviço ativo e suporte a contêineres Linux.
- Docker Compose v2.

## Estrutura

```text
backend/
  cmd/api/                 Entrada da API e encerramento do servidor
  internal/config/         Leitura e validação do ambiente
  internal/database/       Conexão e pool MySQL
  internal/httpapi/        Rotas, cadastros, consultas, validações e testes
  scripts/                 Verificação em um banco isolado
  .env.example
  go.mod
  go.sum
frontend/
  src/components/          Ícones e seleção de registros relacionados
  src/views/               Visão geral, listagem, cadastro e detalhes
  src/resources.ts         Campos e colunas dos módulos
  src/api.ts               Cliente HTTP e tratamento de erros
  .env.example
  package.json
  package-lock.json
database/init/
  001-schema-and-data.sql   Cópia do script SQL fornecido
.env.example               Variáveis do MySQL no Docker
compose.yaml
```

## Preparar o ambiente

Os comandos abaixo são para PowerShell, a partir da raiz do projeto. Em uma nova cópia do repositório, crie os arquivos locais de configuração:

```powershell
Copy-Item .env.example .env
Copy-Item backend/.env.example backend/.env
Copy-Item frontend/.env.example frontend/.env
```

Os `.env` são ignorados pelo Git. Os exemplos contêm credenciais apenas para desenvolvimento local. Se alterar o usuário, a senha ou a porta do MySQL no `.env` da raiz, atualize os valores correspondentes em `backend/.env`.

| Arquivo | Variáveis principais |
| --- | --- |
| `.env` | `MYSQL_PORT`, `MYSQL_USER`, `MYSQL_PASSWORD`, `MYSQL_ROOT_PASSWORD` |
| `backend/.env` | `HTTP_PORT`, `FRONTEND_ORIGIN`, `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` |
| `frontend/.env` | `VITE_API_BASE_URL`, `API_PROXY_TARGET` |

`VITE_API_BASE_URL=/api` usa o proxy do Vite para comunicar o frontend com a API. `API_PROXY_TARGET` define o endereço do backend. Se mudar a porta do backend, ajuste essa variável. Se mudar a origem do frontend, ajuste `FRONTEND_ORIGIN`.

## Iniciar o banco

Com o Docker Desktop ativo:

```powershell
docker compose up -d --wait
docker compose ps
```

O banco fica disponível em `127.0.0.1:3307`, usando o schema `mydb`. O nome do schema é fixado pelo script original. A porta 3307 permite manter o MySQL local na porta 3306.

Na primeira inicialização, o Docker executa `database/init/001-schema-and-data.sql`. A carga contém 19 tabelas, com 10 registros fictícios em cada uma, totalizando 190 registros. O modelo, as chaves, os índices, as restrições e os dados originais foram preservados. A cópia de inicialização define explicitamente `SET NAMES utf8mb4` para importar os textos UTF-8 corretamente. Idade e dias até o vencimento permanecem atributos calculados.

O volume `mysql_data` persiste os dados. Reiniciar o contêiner não repete a carga. Os scripts de inicialização só são executados quando o diretório de dados do MySQL está vazio. Não execute novamente os INSERTs sobre a carga já inserida.

### Correção de caracteres da carga antiga

Para um banco inicializado antes da correção de codificação, execute na raiz, usando PowerShell 7 e com o MySQL ativo:

```powershell
pwsh -NoProfile -File backend/scripts/repair-seed-encoding.ps1
```

O comando salva um backup completo em `.cache/backups/` (ignorado pelo Git) antes de executar `database/maintenance/repair-seed-encoding.sql`. O reparo usa uma transação e compara os bytes com versões corrompidas dos textos conhecidos da seed. Valores já corretos e outros cadastros são preservados; o comando não recria tabelas nem repete os INSERTs. A conexão da API também define `utf8mb4` explicitamente.

Para parar o banco e manter os dados:

```powershell
docker compose stop
```

## Iniciar o backend

Em um terminal:

```powershell
Set-Location backend
go mod download
go run ./cmd/api
```

A API atende em `http://127.0.0.1:8080`. Na inicialização, o backend valida a configuração e verifica a conexão MySQL. Se o banco estiver indisponível, informa o erro e encerra, em vez de anunciar uma conexão inexistente.

| Rota | Resultado |
| --- | --- |
| `GET /api/health` | HTTP 200 com `status: ok` e `database: connected`; HTTP 503 se a conexão falhar |
| `GET /api/overview` | Contagens reais de UBS, suprimentos, lotes e dispensações, com horário da consulta |

O backend configura limites de tempo, pool de conexões e encerramento do servidor. O CORS permite GET, POST, PUT e DELETE a partir da origem definida em `FRONTEND_ORIGIN`. Todas as consultas e gravações usam parâmetros SQL; nomes de tabelas e colunas são definidos no código, nunca recebidos do cliente.

### Cadastros e consultas

Os recursos disponíveis são `ubs`, `funcionarios`, `suprimentos`, `fornecedores`, `lotes`, `medicos`, `pacientes` e `dispensacoes`.

| Rota | Resultado |
| --- | --- |
| `GET /api/{recurso}?q=&page=1&limit=20` | Pesquisa e listagem paginada, com `data`, `total`, `page` e `limit`; limite máximo de 100 por página |
| `GET /api/{recurso}/{identificador}` | Detalhes, contatos e especialidades, quando presentes |
| `POST /api/{recurso}` | Cadastro dos sete recursos cadastrais; resposta HTTP 201 com o identificador criado |
| `PUT /api/{recurso}/{identificador}` | Atualização completa dos campos e contatos dos sete cadastros; resposta HTTP 200 com o identificador atualizado |
| `DELETE /api/{recurso}/{identificador}` | Exclusão do cadastro e dos seus contatos; resposta HTTP 200, ou HTTP 409 se outros registros dependerem dele |
| `GET /api/options/{recurso}?q=` | Opções pesquisáveis para selecionar cadastros relacionados nos formulários |

Codifique identificadores que contenham `/`, como CRM, com `encodeURIComponent` ao montar a URL. O histórico de dispensações permanece somente para consulta, com listagem e detalhes dos itens entregues. O registro operacional de novas dispensações ainda não foi implementado.

Nas páginas de detalhes dos sete cadastros, use **Editar** para abrir o formulário preenchido ou **Excluir** para confirmar a exclusão. A edição reutiliza as validações existentes. Na edição de funcionários, a senha vazia ou omitida mantém o hash atual; uma nova senha segue as mesmas validações e o mesmo bcrypt do cadastro. O PUT recebe todos os campos do formulário e substitui as listas de contatos e especialidades. Alterações de identificadores e exclusões respeitam as chaves estrangeiras existentes, sem alterar o schema nem excluir outros cadastros relacionados. Se ocorrer erro, a transação também desfaz as alterações nos contatos. Registros inexistentes retornam HTTP 404.

Telefones, e-mails e especialidades são enviados como listas de textos e gravados nas tabelas próprias, na mesma transação do cadastro principal. Os novos funcionários recebem senhas com bcrypt; senhas e hashes não são expostos pelas consultas. Os hashes SHA2 da carga original permanecem dados de demonstração. Autenticação ainda não foi implementada.

O backend valida obrigatoriedade, tamanho, tipos, datas, UF, quantidades e formatos dos identificadores. CPF, CNPJ e CNS são conferidos pelo número de dígitos, sem validar dígitos verificadores, para manter compatibilidade com os dados fictícios do trabalho. Identificadores e login duplicados retornam HTTP 409; campos inválidos e vínculos inexistentes retornam HTTP 422. Nenhum lote pode ser cadastrado com saldo negativo ou validade anterior à fabricação. Idade e dias restantes continuam calculados durante a consulta.

## Iniciar o frontend

Em outro terminal, a partir da raiz:

```powershell
Set-Location frontend
npm ci
npm run dev
```

Abra `http://localhost:5173`. O portal possui visão geral, navegação lateral, pesquisa, listagens, formulários e páginas de detalhes. A navegação usa URLs com hash, permitindo voltar e avançar no navegador e abrir diretamente um módulo, por exemplo `#/pacientes` ou `#/lotes/novo`.

O layout foi inspirado na [BVS Saúde Pública Brasil](https://saudepublica.bvs.br): cabeçalho verde, ícones azuis, fundo branco, menu lateral e organização por seções. A aplicação usa identidade própria e não reproduz os logotipos institucionais do site. Em telas pequenas, o menu é recolhido e as colunas se reorganizam. Tabelas podem ser roladas horizontalmente.

Nos formulários, campos obrigatórios são marcados com *. Contatos e especialidades aceitam uma ocorrência por linha. Campos relacionados possuem filtro e seleção do registro; quando houver mais de 50 opções, refine a pesquisa. Após salvar, o portal exibe uma confirmação e abre o detalhe do registro. Erros de validação preservam os valores digitados. A senha do funcionário nunca é exibida na página de detalhes.

## Conferir a integração

Com banco e backend ativos, a partir da raiz:

```powershell
Invoke-RestMethod http://127.0.0.1:8080/api/health
Invoke-RestMethod http://127.0.0.1:8080/api/overview
Invoke-RestMethod http://localhost:5173/api/overview
```

A última chamada passa pelo proxy do frontend. Para conferir a carga completa no MySQL:

```powershell
docker compose exec mysql mysql -u ubs_app -p mydb
```

Informe a senha de `MYSQL_PASSWORD` quando solicitado e use a consulta de contagem ao final do script SQL. Se alterou `MYSQL_USER`, substitua `ubs_app` no comando. O resultado inicial esperado é 19 tabelas com 10 registros cada.

## Builds

No backend:

```powershell
go build -o bin/api.exe ./cmd/api
```

No frontend:

```powershell
npm run build
```

O build do frontend verifica os tipos e gera os arquivos em `frontend/dist`. A API deve receber suas variáveis de ambiente também quando executada pelo binário. O proxy do Vite é de desenvolvimento; a configuração do servidor para servir o frontend compilado e encaminhar `/api` será tratada na etapa de implantação.

## Escopo desta entrega

- Repositório Git inicializado, com arquivos de ambiente e artefatos locais ignorados.
- Dependências declaradas, com `go.sum` e `package-lock.json` para instalação reproduzível.
- Backend Go e frontend Vue/Tailwind configurados.
- MySQL no Docker, com volume persistente e carga do modelo fornecido.
- Rotas para verificar a conexão e consultar um resumo dos dados.
- Cadastro de UBS, funcionários, suprimentos, fornecedores, lotes, médicos e pacientes.
- Listagem, pesquisa, paginação e detalhes nos oito módulos.
- Histórico de dispensações com itens, quantidades, paciente, médico e funcionário.
- Contatos multivalorados, especialidades, validação e tratamento de erros.
- Layout responsivo inspirado na BVS, com navegação integrada à API.

Edição e exclusão estão disponíveis nos sete cadastros, com os estilos existentes. O registro operacional de novas dispensações continua pendente. A lógica de dispensação deverá validar o saldo e atualizar o estoque dentro de uma transação; o script original não implementa essa operação automaticamente.

## Verificação dos cadastros

Os testes de validação podem ser executados no backend com `go test ./...`. O teste de integração é ignorado quando não recebe a configuração de um banco isolado.

Para conferir a persistência dos sete cadastros, os relacionamentos, contatos, senhas, duplicidades, pesquisas e o histórico, execute, com Docker ativo, a partir da raiz:

```powershell
pwsh -NoProfile -File backend/scripts/check-integration.ps1
```

O script cria um banco temporário com prefixo `ubs_aulas11_check_` e identificador aleatório, importa uma cópia do modelo, executa os testes e remove somente esse banco ao final. O banco `mydb` do projeto não é modificado. A operação requer acesso ao Docker e usa as credenciais administrativas do próprio contêiner apenas para a verificação isolada.

## Verificações realizadas em 10/10/2026

- Build do backend concluído com Go 1.23.3.
- Verificação de tipos e build do frontend concluídos com Node.js 22.22.3.
- Configuração do Docker Compose validada e contêiner MySQL saudável.
- Script SQL copiado com o mesmo SHA-256 do arquivo original.
- Consulta completa da carga confirmou 19 tabelas com 10 registros cada.
- `/api/health` respondeu com o banco conectado.
- `/api/overview` respondeu com as quatro contagens iguais a 10.
- Servidor de desenvolvimento do frontend iniciado em `http://localhost:5173`.

### Aulas 11 e 12

- Testes de validação e restrição de origem aprovados.
- Integração com MySQL aprovada para os sete cadastros, consultas de detalhes, pesquisa e paginação dos oito recursos.
- Persistência de contatos e especialidades, hash bcrypt, duplicidades e rejeição de vínculo inexistente conferidos no banco isolado.
- Histórico de dispensações e itens relacionados conferido.
- Banco temporário removido ao final da verificação, preservando `mydb`.
- Verificação de tipos e build do frontend e compilação do backend concluídos.
