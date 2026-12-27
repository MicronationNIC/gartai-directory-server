package main

func minifyJSONC(data []byte) []byte {
    var out []byte
    inString, escaped := false, false

    for i := 0; i < len(data); i++ {
        c := data[i]

        if inString {
            out = append(out, c)
            if escaped {
                escaped = false
            } else if c == '\\' {
                escaped = true
            } else if c == '"' {
                inString = false
            }
            continue
        }

        if c == '"' {
            inString = true
            out = append(out, c)
            continue
        }

        if c == '/' && i+1 < len(data) {
            switch data[i+1] {
            case '/': // Line comment
                i += 2
                for i < len(data) && data[i] != '\n' && data[i] != '\r' {
                    i++
                }
                continue
            case '*': // Block comment
                i += 2
                for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
                    i++
                }
                i++ // Skip '/'
                continue
            }
        }

        if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
            continue
        }

        out = append(out, c)
    }

    return out
}