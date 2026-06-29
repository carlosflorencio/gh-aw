---
engine:
  id: auggie
  display-name: Auggie CLI
  description: Augment Code Auggie CLI with print mode for automation
  runtime-id: auggie
  provider:
    name: augmentcode
  auth:
    - role: session
      secret: AUGMENT_SESSION_AUTH
---

<!-- # Auggie CLI

Shared engine configuration for the Augment Code Auggie CLI. Authentication uses
the session JSON produced by `auggie login` (stored as the AUGMENT_SESSION_AUTH
secret). -->
