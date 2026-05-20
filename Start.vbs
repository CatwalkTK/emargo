' Start.vbs — Windows のみ。.bat がエディタに関連付けられているとき用
' ダブルクリックで cmd.exe 経由により Start.bat を実行します（関連付けを無視）。
Option Explicit
Dim sh, fso, base
Set fso = CreateObject("Scripting.FileSystemObject")
Set sh = CreateObject("WScript.Shell")
base = fso.GetParentFolderName(WScript.ScriptFullName)
sh.Run "cmd.exe /c cd /d """ & base & """ && call Start.bat", 1, False
