// ... (existing imports)

// Inside the forward_auth adaptation logic:
func parseForwardAuth(h *caddyfile.Dispenser, repl *caddy.Replacer) (httpcaddyfile.HandlerBlock, error) {
    // ... existing parsing logic ...
    
    // For each header in copy_headers:
    // 1. Add a request_header -<header> directive to the main route to strip the client-supplied header.
    // 2. Keep the existing handle_response logic to set the header from the auth service response.
    
    // Example implementation logic:
    for _, header := range copyHeaders {
        // Strip incoming header
        block.Append("request_header", "-" + header)
    }
    
    // ... existing handle_response logic ...
}