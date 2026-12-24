# Unstuck 1.0.0 · teste no Windows x64

Feche o Dota 2. Salve o trabalho e aguarde outros downloads terminarem. Use o
PowerShell comum. O ZIP contém binários sem assinatura. Se houver alerta do
SmartScreen, confira a origem e o hash antes de decidir executar.

1. Coloque o ZIP e o arquivo .sha256 na mesma pasta. Abra o PowerShell nela.
   Se o hash divergir, pare.

   ```powershell
   $zip = 'unstuck-1.0.0-windows-amd64.zip'
   $hash = (Get-FileHash $zip -Algorithm SHA256).Hash
   if ($hash -ne ((Get-Content "$zip.sha256" -Raw) -split '\s+')[0]) { throw 'SHA-256 divergente' }
   $hash
   Expand-Archive $zip -DestinationPath .\Unstuck-1.0.0
   cd .\Unstuck-1.0.0
   ```

2. Rode `.\unstuck.exe status --lang pt-BR`. Anote a versão do Windows, o estado
   da Steam, a biblioteca correta e se existe steam.inf. Se houver várias cópias,
   acrescente `--path "D:\SteamLibrary"` com a biblioteca desejada em cada comando.
   Se o arquivo estiver ausente ou o destino estiver errado, pare.
3. Rode `.\unstuck.exe fix --dry-run --lang pt-BR`. Confirme que a Steam e os
   arquivos ficaram como estavam. Anote horário e tamanho do steam.inf original.
4. Rode `.\unstuck.exe fix --lang pt-BR`. Digite **Sim** para confirmar. Anote
   se a Steam fechou e reabriu, o nome do backup, a duração e o estado do
   download. Recuse encerramento forçado no primeiro teste. Após 90 segundos,
   código 6 indica pendência. Confira Downloads na Steam antes de restaurar.
5. Para testar reversão, rode `.\unstuck.exe restore --lang pt-BR` e confirme.
   Confira o backup escolhido e o arquivo recuperado. Se já havia um novo
   steam.inf, ele vira outro backup. Restaurar pode desfazer a correção.
6. Abra `.\unstuck-gui.exe`. Confira Status, Sobre, russo e chinês. Volte a
   pt-BR e confira a biblioteca preenchida, os ícones e a quebra de palavras.
   Repita Corrigir e Restaurar. Se a contagem chegar a zero, teste Continuar
   aguardando e confirme que a Steam não reinicia nem surge outro backup.
   Concluir deve manter o backup disponível. Anote mensagens e tempos.

Após cada comando, consulte `$LASTEXITCODE`. Em caso de problema, envie a etapa,
o código e o arquivo `%APPDATA%\Unstuck\unstuck.log` após revisá-lo. O log
mascara caminhos. O terminal e a janela exibem caminhos completos, então
oculte informações pessoais em capturas.
