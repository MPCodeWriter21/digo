Output tmp/media/out/scratch-file-info.mp4
Set Shell powershell
Set Width 1600
Set Theme { "background": "#1a1b26", "foreground": "#c9d1d9" }
Set Height 900
Set FontSize 18
Set Padding 0
Set Margin 0
Set CursorBlink false
Set TypingSpeed 20ms
Env TZ UTC

Hide
Type "Q:/digo.exe --config Q:/config/tokyo-night.toml Q:/_demo/photos/2025"
Enter
Sleep 2s
Show
Wait+Screen /Explorer/
Sleep 1s
Type "G"
Sleep 500ms
Type "i"
Sleep 3s
Screenshot docs/assets/screenshots/file-info-tokyo-night.png
Escape
Sleep 300ms
Type "q"
Sleep 300ms
