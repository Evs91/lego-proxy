package main

// For Traefik plugins built as shared libraries, the main function
// is typically not used. Traefik loads the plugin and calls the
// exported functions (CreateConfig, New) directly.
// This file is kept for compatibility but may not be executed.
