# PortWatch

Visualizador local de portas e processos. Roda os comandos nativos de cada SO
(`netstat`/`tasklist` no Windows, `ss` no Linux, `lsof` no macOS), cruza porta → PID → processo,
e serve uma tabela com filtros em `http://localhost:8080`. Inclui kill de processo com confirmação.

Arquitetura ports-and-adapters: a porta `PortScanner` (domínio) tem três adapters de saída,
um por SO, selecionados em runtime por `ScannerConfig`.

## Rodar em dev

```bash
mvn spring-boot:run
```

O navegador abre sozinho em `localhost:8080`. O servidor escuta só em `127.0.0.1`
(não fica acessível pela rede).

## Build do JAR

```bash
mvn clean package
java -jar target/portwatch.jar
```

## Gerar executável nativo (sem exigir Java instalado)

`jpackage` já vem no JDK 21. Ele embute o runtime e gera um instalador/app por SO.

### Windows (.exe / instalador)
```bash
mvn clean package
jpackage --type app-image ^
  --name PortWatch ^
  --input target ^
  --main-jar portwatch.jar ^
  --main-class org.springframework.boot.loader.launch.JarLauncher ^
  --icon icon.ico ^
  --win-console
```
Para pedir elevação de admin automaticamente, gere com `--type msi` e/ou ajuste o
manifest do .exe (`requireAdministrator`). Sem admin o app funciona, mas o nome/PID
de processos de *outros* usuários pode aparecer como `?` e o kill desses processos falha.

### Linux
```bash
jpackage --type app-image --name PortWatch --input target \
  --main-jar portwatch.jar \
  --main-class org.springframework.boot.loader.launch.JarLauncher
```
O `ss` lista o processo dono só com privilégio. Rode com `sudo` para ver PID/nome de tudo.

### macOS
```bash
jpackage --type dmg --name PortWatch --input target \
  --main-jar portwatch.jar \
  --main-class org.springframework.boot.loader.launch.JarLauncher
```
O `lsof` precisa de privilégio para ver processos de outros usuários.

## Endpoints
- `GET /api/ports` — lista de portas/conexões
- `GET /api/os` — SO detectado
- `POST /api/kill/{pid}` — encerra o processo dono do PID

## Notas de segurança
- O backend só escuta em loopback. Nenhuma porta nova é exposta na rede.
- Linhas com escuta em `0.0.0.0` / `::` são marcadas como **expostas** (visíveis na LAN) —
  é o que você quer checar por segurança.
- Não há varredura remota (tipo nmap): a ferramenta só reporta o estado do *seu* host.
