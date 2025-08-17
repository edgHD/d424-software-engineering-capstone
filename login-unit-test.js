// Test configuration
const TEST_CONFIG = {
    apiBase: 'http://localhost:8080/api'
}

// HTTP helper function
async function makeRequest(endpoint, options = {}) {
    const url = `${TEST_CONFIG.apiBase}${endpoint}`
    const defaultOptions = {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json',
        }
    }

    const config = { ...defaultOptions, ...options }

    try {
        const response = await fetch(url, config)
        const data = await response.json()

        return {
            status: response.status,
            ok: response.ok,
            data: data
        }
    } catch (error) {
        throw new Error(`Network error: ${error.message}`)
    }
}

// Login function to test
async function loginUser(credentials) {
    return await makeRequest('/auth/login', {
        method: 'POST',
        body: JSON.stringify(credentials)
    })
}

// Simple login test function
async function testLogin(username, password) {
    console.log('🧪 Testing login...')
    console.log(`👤 Username: ${username}`)
    console.log(`🔐 Password: ${'*'.repeat(password.length)}`)

    try {
        const response = await loginUser({ username, password })
        console.log(`📊 Status: ${response.status}`)

        if (response.ok) {
            console.log('✅ LOGIN SUCCESSFUL!')
            console.log('📄 Response:', response.data)

            if (response.data.data && response.data.data.token) {
                const token = response.data.data.token
                console.log(`🎫 Token: ${token.substring(0, 20)}...`)

                if (response.data.data.user) {
                    const user = response.data.data.user
                    console.log(`👤 User: ${user.username} (${user.role})`)
                }
            }

            return true
        } else {
            console.log('❌ LOGIN FAILED!')
            console.log('📄 Error:', response.data)
            return false
        }

    } catch (error) {
        console.error('❌ LOGIN ERROR!')
        console.error('📄 Details:', error.message)
        return false
    }
}

// Export for different environments
if (typeof module !== 'undefined' && module.exports) {
    // Node.js environment
    module.exports = {
        testLogin,
        loginUser,
        TEST_CONFIG
    }
} else {
    // Browser environment
    window.LoginTester = {
        testLogin,
        loginUser,
        TEST_CONFIG
    }
}

// Auto-run if in browser and not in module context
if (typeof window !== 'undefined' && typeof module === 'undefined') {
    console.log('🌐 Login Unit Test Ready!')
    console.log('💡 Usage:')
    console.log('   LoginTester.testLogin("username", "password")  - Test custom credentials')
}