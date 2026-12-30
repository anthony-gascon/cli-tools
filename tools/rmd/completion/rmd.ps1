Register-ArgumentCompleter -Native -CommandName rmd, rmd.exe -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $tokens = $commandAst.CommandElements | ForEach-Object { $_.ToString() }
    $prev = if ($tokens.Count -ge 2) { $tokens[-2] } else { "" }

    switch ($prev) {
        "--move" {
            Get-ChildItem -Directory -Filter "$wordToComplete*" | ForEach-Object {
                [System.Management.Automation.CompletionResult]::new($_.Name, $_.Name, 'ParameterValue', $_.Name)
            }
            return
        }
        { $_ -in "--min-size", "--max-size" } {
            $sizes = if ($wordToComplete -match '^[0-9]+([.][0-9]+)?$') {
                @("${wordToComplete}b", "${wordToComplete}k", "${wordToComplete}M", "${wordToComplete}G")
            } else {
                @("100b", "1k", "10k", "100k", "1M", "10M", "100M", "1G")
            }
            $sizes | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
                [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
            }
            return
        }
        "--name" {
            @("'*.mp4'", "'*.jpg'", "'*.webp'", "'*.png'", "'*.tmp'") | ForEach-Object {
                [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
            }
            return
        }
    }

    $opts = @("-d", "--duplicates", "--name", "--min-size", "--max-size", "--move", "--exclude", "-l", "--list", "-h", "--help")
    $opts | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}
