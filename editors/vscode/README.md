# raphael Drawfile for VS Code

Syntax colouring of raphael Drawfiles (`*.dro`): keywords, objects, the words `FROM`, `AS`, `TO`, `ONTO`, `ABOVE`, `BELOW`, `TOP` and `BOTTOM`, `ARG` names, `${...}`, quoted strings, parameter names, colours, numbers, `true`, `false`, `none`, the gradient forms and comments. `#` comments lines (Ctrl+/), and brackets and quotes close themselves. An unquoted layer name is not coloured: a grammar cannot tell it from a word such as `AS`.

No code runs: the extension is a TextMate grammar (`syntaxes/drawfile.tmLanguage.json`) and a language configuration.

## Install by hand

Link this directory into VS Code's extensions, then reload the window (Ctrl+Shift+P, "Developer: Reload Window"):

```sh
ln -s "$PWD/editors/vscode" ~/.vscode/extensions/dihedron.raphael-drawfile-0.1.0
```

On Windows, copy the directory to `%USERPROFILE%\.vscode\extensions\dihedron.raphael-drawfile-0.1.0`. Remove the link or the copy to uninstall.

To try it without installing, open a window that loads it for that session only:

```sh
code --extensionDevelopmentPath="$PWD/editors/vscode" _test
```

"Developer: Inspect Editor Tokens and Scopes" shows the scope of the word under the cursor.

## Keeping it in step

`TestGrammar` (`pkg/drawfile/grammar_test.go`) fails when the grammar misses a keyword or an object of the parser.
