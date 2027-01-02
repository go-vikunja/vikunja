import DOMPurify from 'dompurify'
import {getConfiguredLinkProtocols} from './linkProtocols'

const customLinkValidator = DOMPurify(window)
customLinkValidator.setConfig({ALLOW_UNKNOWN_PROTOCOLS: true})

DOMPurify.addHook('uponSanitizeAttribute', (node, attribute) => {
	if (!(node instanceof HTMLAnchorElement) || attribute.attrName !== 'href') {
		return
	}

	const protocol = /^[a-z][a-z0-9-]*(?=:)/i.exec(attribute.attrValue)?.[0].toLowerCase()
	if (protocol && getConfiguredLinkProtocols(window.ADDITIONAL_LINK_PROTOCOLS).includes(protocol)) {
		// Check opted-in anchor hrefs separately so DOMPurify still sanitizes every other attribute normally.
		attribute.forceKeepAttr = customLinkValidator.isValidAttribute('a', 'href', attribute.attrValue)
	}
})

// Forced rather than allowed: target leaks window.opener, and a description's own rel could drop noopener.
DOMPurify.addHook('afterSanitizeAttributes', node => {
	if (node.hasAttribute('target')) {
		node.setAttribute('rel', 'noopener noreferrer')
	}
})

export function sanitizeProjectDescription(description: string): string {
	return DOMPurify.sanitize(description, {
		ADD_ATTR: ['target'],
		FORBID_ATTR: ['style'],
		FORBID_TAGS: ['style', 'form', 'input', 'button', 'select', 'textarea'],
	})
}
