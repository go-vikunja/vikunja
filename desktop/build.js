// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

const fs = require('fs')
const path = require('path')
const {execSync} = require('child_process')

const API_URL_SCRIPT_RE = /<script>(?:(?!<\/script>)[\s\S])*window\.API_URL(?:(?!<\/script>)[\s\S])*<\/script>/
const INLINE_SCRIPT_RE = /<script\b((?:"[^"]*"|'[^']*'|[^>"'])*)>/gi

// Helper function to replace text in a file
async function replaceTextInFile(filePath, searchValue, replaceValue) {
	const data = await fs.promises.readFile(filePath, 'utf8')
	const result = data.replace(searchValue, replaceValue)
	await fs.promises.writeFile(filePath, result, 'utf8')
}

async function renameDistFilesToUnstable(currentVersion) {
	const directory = 'dist'
	const files = await fs.promises.readdir(directory)
	for (const file of files) {
		if (file.includes(currentVersion)) {
			const newName = file.replace(currentVersion, 'unstable')
			await fs.promises.rename(
				path.join(directory, file),
				path.join(directory, newName),
			)
			console.log(`Renamed: ${file} -> ${newName}`)
		}
	}
}

// Copies the built frontend next to main.js. Needed for development too, see README.md.
async function prepareFrontend() {
	const frontendSourceDir = path.resolve(__dirname, '../frontend/dist')
	const frontendDir = path.resolve(__dirname, 'frontend')
	const indexFilePath = path.join(frontendDir, 'index.html')

	console.log('Step 1: Copying frontend files...')
	await fs.promises.rm(frontendDir, { recursive: true, force: true })
	await fs.promises.cp(frontendSourceDir, frontendDir, { recursive: true })

	console.log('Step 2: Externalising the API_URL script in index.html...')
	// Kept out of index.html so the CSP can stay on script-src 'self' without a hash.
	const indexHtml = await fs.promises.readFile(indexFilePath, 'utf8')
	if (!API_URL_SCRIPT_RE.test(indexHtml)) {
		throw new Error(`${indexFilePath} has no inline window.API_URL script; the desktop CSP assumes script-src 'self' with no inline scripts`)
	}
	const rewrittenHtml = indexHtml.replace(API_URL_SCRIPT_RE, '<script src="/api-url.js"></script>')
	const remainingInlineScripts = [...rewrittenHtml.matchAll(INLINE_SCRIPT_RE)]
		.filter(([, attrs]) => !/(^|[\s/])src\s*=/i.test(attrs))
	if (remainingInlineScripts.length > 0) {
		throw new Error(`${indexFilePath} still has an inline script; the desktop CSP is script-src 'self', which blocks it`)
	}
	await fs.promises.writeFile(indexFilePath, rewrittenHtml, 'utf8')
	await fs.promises.writeFile(path.join(frontendDir, 'api-url.js'), "window.API_URL = ''\n", 'utf8')
}

// Main function to execute the script steps
async function main() {
	const args = process.argv.slice(2)
	if (args.length === 0) {
		console.error('Error: Version placeholder argument is required.')
		console.error('Usage: node build.js prepare | <version-placeholder> [keep-version-in-filenames]')
		process.exit(1)
	}

	if (args[0] === 'prepare') {
		await prepareFrontend()
		return
	}

	const versionPlaceholder = args[0]
	const keepVersionInFileNames = args[1] === 'true'
	const packageJsonPath = path.join(__dirname, 'package.json')

	console.log(`Building version ${versionPlaceholder}`)

	await prepareFrontend()

	console.log('Step 3: Updating version in package.json...')
	await replaceTextInFile(packageJsonPath, /\${version}/g, versionPlaceholder)
	await replaceTextInFile(
		packageJsonPath,
		/"version": ".*"/,
		`"version": "${versionPlaceholder}"`,
	)

	console.log('Step 4: Building...')
	execSync('pnpm dist', {stdio: 'inherit'})

	if (!keepVersionInFileNames) {
		console.log('Step 5: Renaming release files...')
		await renameDistFilesToUnstable(versionPlaceholder)
	}

	console.log('All steps completed successfully!')
}

main().catch(err => {
	console.error('An error occurred:', err.message)
	process.exit(1)
})
