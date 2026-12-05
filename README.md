# Controle de suprimentos e dispensações em UBS

Projeto acadêmico da disciplina de Projetos de Banco de Dados da UFGD, desenvolvido por Harcyldo Leonardo Viana Winkelmann. Gerencia os cadastros das Unidades Básicas de Saúde e registra entregas de suprimentos aos pacientes, relacionando funcionários, médicos e lotes e atualizando o estoque.

**Tecnologias:** Go, Vue 3, TypeScript, Vite, Tailwind CSS e MySQL 8.0. O MySQL executa no Docker; backend e frontend executam nos terminais da máquina.

Repositório: [harcyldowinkelmann/projeto-banco-dados](https://github.com/harcyldowinkelmann/projeto-banco-dados).

## 1. Pré-requisitos

- Git e **Git Bash** no Windows, para os comandos principais deste README.
- Go **1.23 ou superior**.
- Node.js **22.12 ou superior**, com npm.
- Docker Desktop aberto, com suporte a contêineres Linux e Docker Compose v2.
- Acesso à internet na primeira instalação, para baixar as dependências e a imagem do MySQL.

PowerShell 7 (`pwsh`) é necessário apenas para os scripts opcionais de integração e reparo da carga antiga.

## 2. Obter o projeto e configurar o ambiente

No **Git Bash**:

```bash
git clone https://github.com/harcyldowinkelmann/projeto-banco-dados.git
cd projeto-banco-dados

cp -n .env.example .env
cp -n backend/.env.example backend/.env
cp -n frontend/.env.example frontend/.env
```

Se já possui o projeto, abra o Git Bash na pasta que contém `compose.yaml`, `backend/` e `frontend/` e execute apenas as cópias que forem necessárias. O `cp -n` preserva arquivos de configuração já existentes.

Os exemplos estão preparados para execução local e usam os seguintes valores:

| Configuração | Valor padrão |
| --- | --- |
| Interface | `http://localhost:5173` |
| API | `http://127.0.0.1:8080` |
| MySQL | `127.0.0.1:3307` |
| Banco/schema | `mydb` |
| Usuário do banco | `ubs_app` |
| Senha do banco | `ubs_dev_password` |
| Senha administrativa do MySQL no Docker | `mysql_root_dev_password` |

Essas são credenciais de desenvolvimento do **banco de dados**. A interface não solicita essas credenciais.

- `.env`: configuração do MySQL no Docker.
- `backend/.env`: conexão da API com o MySQL e origem permitida do frontend.
- `frontend/.env`: `VITE_API_BASE_URL=/api` e `API_PROXY_TARGET=http://127.0.0.1:8080` para o proxy do Vite.

Se alterar usuário, senha ou porta do banco, atualize também `backend/.env`. Se alterar a porta da API, ajuste `API_PROXY_TARGET` em `frontend/.env`. Se alterar o endereço do frontend, ajuste `FRONTEND_ORIGIN` em `backend/.env`. Os arquivos `.env` locais são ignorados pelo Git; os `.env.example` fazem parte da entrega.

## 3. Iniciar o banco de dados

Com Docker Desktop aberto, execute na **raiz do projeto**:

```bash
docker compose up -d --wait
docker compose ps
```

Aguarde o serviço MySQL ficar `healthy`. A porta padrão é **3307**, permitindo manter outro MySQL local na porta 3306.

Na primeira inicialização, o Docker executa automaticamente `database/init/001-schema-and-data.sql`, criando **19 tabelas com 10 registros fictícios cada: 190 registros iniciais**. O script define `SET NAMES utf8mb4` para preservar os acentos. Não é necessário executar a seed manualmente.

O volume `mysql_data` mantém os dados entre reinicializações. As contagens aumentam com os novos cadastros e dispensações. A carga automática só ocorre quando o diretório de dados do MySQL está vazio; não repita os INSERTs sobre um banco já carregado.

As variáveis `MYSQL_USER` e `MYSQL_PASSWORD` criam o usuário na primeira inicialização. Alterar apenas o `.env` depois disso não modifica o usuário ou a senha já gravados no banco existente.

## 4. Iniciar o backend

Em um terminal **Git Bash**, partindo da raiz:

```bash
cd backend
go mod download
go run ./cmd/api
```

Mantenha esse terminal aberto. O backend verifica a conexão com o MySQL antes de disponibilizar a API.

Acesse **http://127.0.0.1:8080/api/health** para conferir a conexão. O resultado esperado é:

```json
{"database":"connected","status":"ok"}
```

A raiz `http://127.0.0.1:8080/` retorna **404**, pois a API não possui página inicial nesse endereço. A interface é acessada pela porta 5173.

## 5. Iniciar o frontend e acessar o sistema

Abra **outro terminal Git Bash**, na raiz do projeto:

```bash
cd frontend
npm ci
npm run dev
```

Mantenha esse terminal aberto e acesse **[http://localhost:5173](http://localhost:5173)**. O acesso é direto, sem login.

`go mod download` e `npm ci` instalam as dependências. Nas próximas execuções, basta iniciar o banco e executar `go run ./cmd/api` em `backend/` e `npm run dev` em `frontend/`.

O Go não recarrega o código automaticamente. Após atualizar o backend, encerre o processo com **Ctrl + C no terminal em que ele foi iniciado** e execute novamente `go run ./cmd/api`.

## 6. Utilizar os cadastros e o CRUD

O menu contém UBS, funcionários, suprimentos, fornecedores, lotes, médicos, pacientes e dispensações.

Nos **sete cadastros**, estão disponíveis:

1. **Criar:** abrir o módulo, clicar em **Cadastrar**, preencher o formulário e salvar.
2. **Consultar:** pesquisar na listagem e abrir **Ver detalhes**.
3. **Atualizar:** na página de detalhes, clicar em **Editar**, alterar os campos e salvar.
4. **Excluir:** na página de detalhes, clicar em **Excluir** e confirmar.

Identificadores devem ser únicos. As chaves estrangeiras impedem excluir ou alterar o identificador de um registro usado por outros cadastros; nesse caso, a interface informa o impedimento. Telefones, e-mails e especialidades aceitam uma ocorrência por linha e são gravados nas tabelas próprias.

Na edição de funcionários, senha em branco mantém a atual. Novas senhas usam bcrypt e não são exibidas nas consultas. CPF, CNPJ e CNS são validados pelo tamanho e formato, sem conferência de dígitos verificadores, para admitir os dados fictícios do projeto.

## 7. Registrar uma dispensação e demonstrar os relacionamentos

1. Abra **Dispensações → Registrar dispensação**.
2. Informe um **protocolo único** e a data de emissão da receita.
3. Selecione o **funcionário responsável**. Sua UBS será exibida e determinará os lotes disponíveis.
4. Selecione o **paciente** e o **médico prescritor**.
5. Escolha um lote e informe a quantidade entregue. Use **Adicionar lote** para incluir outros itens.
6. Confira os dados e clique em **Confirmar dispensação**.
7. Consulte a entrega no histórico e confira o saldo atualizado no módulo **Lotes e validade**.

A seleção mostra suprimento, número do lote, saldo e validade. São oferecidos lotes com saldo positivo da UBS do funcionário. Cada lote deve ser informado uma única vez na entrega, com quantidade inteira positiva.

O backend grava, em **uma única transação**:

- `DISPENSACAO`, vinculando funcionário, paciente e médico e registrando automaticamente data e hora da entrega.
- `ITEM_DISPENSACAO`, vinculando cada lote à entrega com sua quantidade.
- A baixa do saldo de cada `LOTE`.

Se algum item for inválido ou não houver saldo suficiente, toda a operação é desfeita. Os lotes são bloqueados durante a transação para controlar retiradas simultâneas. As dispensações registradas possuem consulta e detalhes; **edição e exclusão de dispensações não estão disponíveis**.

Nos detalhes, os identificadores de paciente, funcionário e médico e os números dos lotes permitem abrir os respectivos cadastros. Uma entrega com vários lotes demonstra a relação **N:N** entre dispensação e lote. Para demonstrá-la com a carga inicial, cadastre antes um segundo lote na mesma UBS do funcionário escolhido: os lotes originais estão distribuídos entre unidades diferentes.

Idade e dias restantes para o vencimento são calculados durante a consulta. A validade é exibida para conferência; não há bloqueio automático de lotes vencidos.

## 8. Encerrar os serviços

Pressione **Ctrl + C** em cada terminal onde backend e frontend estiverem rodando. Depois, na raiz:

```bash
docker compose stop
```

Os dados do banco permanecem no volume. Para iniciá-lo novamente, use `docker compose up -d --wait`.

## 9. Problemas comuns

| Situação | Como resolver |
| --- | --- |
| `ECONNREFUSED 127.0.0.1:8080` no frontend | Confira se o backend iniciou e se a porta corresponde a `API_PROXY_TARGET`. Leia o erro no terminal do backend. |
| Backend não conecta ao MySQL | Confira Docker Desktop, `docker compose ps` e os valores em `.env` e `backend/.env`. |
| Porta 8080 ou 5173 em uso | Já existe um processo utilizando a porta. Encerre o processo correspondente no terminal em que foi iniciado antes de abrir outra instância. |
| Resposta inválida ao editar/excluir | Reinicie o backend após atualizar o código. Se persistir, confira a resposta na aba Network do navegador e o terminal da API. |
| Identificador duplicado | Escolha um código, protocolo ou identificador ainda não cadastrado. |
| Exclusão bloqueada | O registro está vinculado a outros dados e a chave estrangeira impede a exclusão. |
| Nenhum lote disponível para a entrega | Confira se há lotes com saldo na UBS do funcionário selecionado e se o filtro de pesquisa corresponde ao item desejado. |
| Acentos corrompidos em uma carga antiga | Execute o reparo abaixo. Novas instalações já usam a seed com UTF-8 explícito. |

### Reparar a codificação de uma carga antiga

Com MySQL ativo, execute na raiz, em um terminal com PowerShell 7 disponível:

```bash
pwsh -NoProfile -File backend/scripts/repair-seed-encoding.ps1
```

O script salva um backup completo em `.cache/backups/` antes de executar `database/maintenance/repair-seed-encoding.sql`. A correção é transacional e compara os bytes com versões corrompidas dos textos conhecidos da seed. Preserva valores já corretos e outros cadastros, sem recriar tabelas ou repetir INSERTs. Os backups locais são ignorados pelo Git.

## 10. Estrutura e verificações opcionais

```text
backend/
  cmd/api/                    Entrada da API
  internal/config/            Variáveis de ambiente
  internal/database/          Conexão MySQL em utf8mb4
  internal/httpapi/           CRUD, dispensação, consultas e testes
  scripts/                    Integração e reparo da carga antiga
  .env.example
  go.mod / go.sum
frontend/
  src/components/             Campos de seleção e ícones
  src/views/                  Visão geral, cadastros, detalhes e dispensação
  src/api.ts                  Cliente HTTP
  src/resources.ts            Definição dos módulos
  .env.example
  package.json / package-lock.json
database/
  init/001-schema-and-data.sql Estrutura e carga inicial
  maintenance/                Correção de codificação da seed
.env.example                  Configuração do MySQL no Docker
compose.yaml                  Serviço MySQL e volume persistente
README.md                     Instruções de instalação, execução e uso
```

### API

| Método e rota | Finalidade |
| --- | --- |
| `GET /api/health` | Verificar conexão com o banco. |
| `GET /api/overview` | Consultar contagens reais dos módulos principais. |
| `GET /api/{recurso}?q=&page=1&limit=20` | Pesquisar e listar registros com paginação. |
| `GET /api/{recurso}/{identificador}` | Consultar detalhes. |
| `POST /api/{recurso}` | Criar um dos sete cadastros. |
| `PUT /api/{recurso}/{identificador}` | Atualizar um dos sete cadastros. |
| `DELETE /api/{recurso}/{identificador}` | Excluir um dos sete cadastros. |
| `POST /api/dispensacoes` | Registrar entrega, itens e baixa de estoque. |
| `GET /api/options/{recurso}?q=` | Consultar opções dos campos relacionados. |
| `GET /api/options/lotes?funcionario_cpf=...&q=` | Consultar lotes com saldo da UBS do funcionário. |

Os recursos são `ubs`, `funcionarios`, `suprimentos`, `fornecedores`, `lotes`, `medicos`, `pacientes` e `dispensacoes`. Identificadores com `/`, como CRM, devem ser codificados com `encodeURIComponent` ao montar URLs. O PUT recebe todos os campos do formulário e substitui as listas de contatos e especialidades. Erros de campos retornam HTTP 422; duplicidades, vínculos que impedem alterações e saldo insuficiente retornam HTTP 409; registros inexistentes retornam HTTP 404.

### Compilação e testes disponíveis

Na pasta `backend/`:

```bash
go build -o bin/api.exe ./cmd/api
go test ./...
```

Na pasta `frontend/`:

```bash
npm run build
```

O build do frontend verifica os tipos e gera `frontend/dist`. O backend carrega seu `.env` a partir do diretório de execução; execute o binário a partir de `backend/` ou forneça as variáveis pelo ambiente. O proxy de `/api` descrito neste README funciona com o servidor de desenvolvimento do Vite; uma implantação dos arquivos compilados exige configurar o servidor que receberá essas requisições.

Para a integração existente com MySQL isolado, execute na raiz:

```bash
pwsh -NoProfile -File backend/scripts/check-integration.ps1
```

Esse script cria um banco temporário com prefixo `ubs_aulas11_check_`, importa a seed, verifica os sete cadastros e consultas relacionadas e remove o banco temporário ao final. O banco `mydb` do projeto não é modificado. Sem essa configuração isolada, o teste de integração é ignorado pelo `go test ./...`.

Os testes disponíveis não cobrem integralmente as operações de atualização, exclusão e dispensação.
