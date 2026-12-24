# Unstuck

[English](README.md) · [Teste no Windows](TESTING.md) · [Contribuição](CONTRIBUTING.md)

**Correção reversível para uma atualização travada do Dota 2.** O Unstuck
renomeia apenas o steam.inf e abre a Steam. Não faz downloads, não envia
telemetria e não instala serviços. A própria Steam pode acessar a internet.
O procedimento não garante que o download termine ou fique mais rápido.

![Janela do Unstuck com biblioteca temporária no Linux](docs/screenshots/pt_BR.png)

Captura da aplicação executada no Linux com Xvfb e **biblioteca simulada**.
Um teste no Windows com a Steam confirmou o backup e a restauração.
Como não havia atualização pendente, a eficácia do aplicativo em uma atualização
travada ainda precisa de validação. A interface mais recente foi exercitada no
Linux com Xvfb.

## Como usar

Confira o SHA-256 e extraia o pacote. Use uma conta comum. Os binários não são
assinados. O SmartScreen no Windows e o Gatekeeper no macOS podem emitir
avisos ou bloquear a execução. Confira origem e integridade antes de decidir
prosseguir. Mantenha as proteções do sistema ativas.

Feche o Dota 2 e salve outros trabalhos. Abra `unstuck-gui.exe` no Windows ou
`./unstuck-gui` no Linux e macOS. Confira o destino e clique em **Corrigir**.
Para escolher uma instalação, cole a pasta da biblioteca ou do jogo e clique
em **Status**. **Restaurar** recupera o último backup e guarda o steam.inf
atual em outro backup, se houver.

Com uma única instalação detectada, o campo é preenchido automaticamente.
O painel de atividade usa ícones e cores para diferenciar sucessos, avisos e
erros. Ao fim da contagem de 90 segundos, **Continuar aguardando** monitora
o arquivo por mais 90 segundos sem reiniciar a Steam. **Concluir** encerra a
espera e mantém o backup. **Restaurar** pede confirmação antes de fechar a Steam.

```powershell
.\unstuck.exe status
.\unstuck.exe fix --dry-run
.\unstuck.exe fix --path "D:\SteamLibrary" --lang pt-BR
.\unstuck.exe restore
.\unstuck.exe --version
```

No Linux e macOS use `./unstuck`. A detecção consulta o registro do Windows,
diretórios padrão do Linux (nativo, Flatpak e Snap) e macOS, libraryfolders.vdf
e appmanifest_570.acf. Sem manifesto, procura a pasta padrão do Dota 2.
A seleção manual do jogo exige um cliente Steam detectável para reiniciá-lo.

- `--dry-run` simula a operação. Apenas o log de diagnóstico é gravado.
- `--yes` pula a primeira confirmação. Forçar o fechamento após 30 segundos
  ou restaurar após a espera exige consentimento separado. Digite **Sim** em
  português. Enter sem texto recusa.
- `--lang` aceita en, pt-BR, es, ru, zh-CN, it e fr. O idioma segue o sistema,
  com inglês como alternativa. No Windows a saída usa UTF-8. Escolha uma fonte
  de terminal que cubra os caracteres desejados.

| Código | Significado |
|---|---|
| 0 | Operação ou simulação concluída, status pronto |
| 1 | Argumentos inválidos |
| 2 | Instalação ausente ou ambígua, metadados inválidos, arquivo ou backup ausente |
| 3 | Dota 2 aberto |
| 4 | Cancelamento ou Steam ainda aberta |
| 5 | Erro de permissão, arquivo ou processo |
| 6 | Recriação pendente após 90 segundos |

## Correção manual

1. Saia do Dota 2 e feche a Steam completamente.
2. Abra `<biblioteca>\steamapps\common\dota 2 beta\game\dota`.
3. Renomeie steam.inf para um nome único. O Unstuck usa
   `steam.inf.bak.AAAAMMDD-HHMMSS.nnnnnnnnnZ`, em UTC.
4. Abra a Steam e confira Downloads. O arquivo pode demorar para voltar.
   Se continuar travado, vá a Propriedades → Arquivos instalados → Verificar
   integridade dos arquivos do jogo. A restauração continua disponível.

Para restaurar à mão, feche ambos, guarde o arquivo atual com outro nome e
renomeie o backup desejado para steam.inf. Evite operações simultâneas.
Em caso de acesso negado, confira as permissões da pasta antes de elevar privilégios.

O log fica em `Unstuck/unstuck.log` dentro de `%APPDATA%` no Windows,
`$XDG_CONFIG_HOME` (padrão `~/.config`) no Linux ou
`~/Library/Application Support` no macOS. Registra caminhos mascarados, etapas,
horários, backups e códigos de erro. A janela e o terminal exibem caminhos
completos. Revise os dados antes de compartilhá-los.

## Compilação

Use Go 1.27.1 ou compatível, CGO e compilador C nativo. No Ubuntu instale
ferramentas de compilação e `libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`.
Use as ferramentas de linha de comando do Xcode no macOS ou MinGW-w64 no Windows.

```sh
go test ./...
go vet ./...
make build
bash scripts/package.sh "$(go env GOOS)" "$(go env GOARCH)"
# Windows x64 a partir do Linux com MinGW-w64 e Python 3
CC=x86_64-w64-mingw32-gcc WINDRES=x86_64-w64-mingw32-windres make windows
```

No Windows, use Git Bash com GCC e windres no PATH. Execute
`bash scripts/windows.sh` e `PYTHON=python bash scripts/package.sh windows amd64`.
Os pacotes ficam em dist/. O [GitHub Actions](https://github.com/leosgarcia/unstuck/actions/workflows/ci.yml)
testa e compila cada plataforma em um runner nativo. Até a primeira release,
baixe os artefatos de uma execução bem-sucedida da main.
Somente o envio separado da tag v1.0.0 aciona a release.

## Créditos

[Leonardo Garcia](https://github.com/leosgarcia) · [Licença MIT](LICENSE).
Ícone original. [Noto Sans SC](assets/fonts/OFL.txt) sob SIL OFL 1.1.
[Licenças de terceiros](THIRD_PARTY.txt). Projeto independente, sem vínculo
ou endosso da Valve.

---
<div align="center">
  <a href="https://buymeacoffee.com/leosgarcia" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me A Coffee" style="height: 60px !important;width: 217px !important;" ></a>
</div>
