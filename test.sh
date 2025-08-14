#!/bin/bash

echo "Recipe Hub Authentication Test"
echo "=============================="
echo ""
echo "Starting server on http://localhost:8080"
echo ""
echo "Available routes:"
echo "  / - Home page"
echo "  /register - Registration form"
echo "  /login - Login form"
echo "  /recipes - Protected route (requires login)"
echo "  /profile - User profile (requires login)"
echo ""
echo "Press Ctrl+C to stop the server"
echo ""

./recipe-hub