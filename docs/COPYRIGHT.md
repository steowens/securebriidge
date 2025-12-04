# Copyright and Licensing

## Copyright Header

All source files in this project should include the following copyright header:

```go
// Copyright (c) 2024 Steve
//
// This file is part of SecureBridge.
//
// SecureBridge is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// SecureBridge is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with SecureBridge. If not, see <https://www.gnu.org/licenses/>.
```

## Adding Headers

### Automatic Method

**On Linux/macOS:**
```bash
./scripts/add-copyright-headers.sh
```

**On Windows (PowerShell):**
```powershell
.\scripts\add-copyright-headers.ps1
```

### Manual Method

1. Copy the header from `.copyright-header.txt`
2. Paste it at the top of each `.go` file
3. Ensure there's a blank line after the header before the `package` statement

## Customizing the Header

Edit these files to customize the copyright information:
- `scripts/add-copyright-headers.sh` - Line 6: Change `AUTHOR`
- `scripts/add-copyright-headers.ps1` - Line 5: Change `$Author`
- `.copyright-header.txt` - Edit directly

## License

This project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)**.

### What this means:

✅ **You CAN:**
- Use this software commercially
- Modify the code
- Distribute it
- Use it privately
- Use it for patent purposes

⚠️ **You MUST:**
- **Disclose source code** - If you run a modified version on a server, you must make the source available to users
- **Include license** - Include the AGPL-3.0 license with any distribution
- **State changes** - Document any changes you make to the code
- **Use same license** - Derivative works must use AGPL-3.0

❌ **You CANNOT:**
- Hold the authors liable
- Use the authors' names for endorsement without permission

### Key AGPL-3.0 Requirement

The **network copyleft** provision means:
- If you modify SecureBridge and run it as a service
- Users who interact with it over a network
- Have the right to receive the complete source code of your modifications

This ensures the software remains free and open, even when used as a service.

## Third-Party Licenses

This project uses the following third-party libraries:

- **gorilla/websocket** - BSD 2-Clause License
- **google/uuid** - BSD 3-Clause License
- **gopkg.in/yaml.v3** - MIT License and Apache 2.0

See `go.mod` for complete dependency list.

## Contributing

By contributing to this project, you agree that your contributions will be licensed under the AGPL-3.0 license.

### Contributor License Agreement

When you submit code:
1. You certify you have the right to submit the code
2. You grant us (and everyone else) the right to use your contribution under AGPL-3.0
3. You understand your contribution and all related information is public

## Questions

For licensing questions, please open an issue on GitHub.

## Resources

- [Full AGPL-3.0 Text](../LICENSE)
- [AGPL-3.0 FAQ](https://www.gnu.org/licenses/gpl-faq.html)
- [Why AGPL?](https://www.gnu.org/licenses/why-affero-gpl.html)
