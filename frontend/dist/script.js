const API_BASE_URL = '/api';

const PAGE_HREF = {
    landing: 'landing.html',
    'candidate-dashboard': 'candidate-dashboard.html',
    'employer-dashboard': 'employer-dashboard.html',
    'register-candidate': 'register-candidate.html',
    'register-employer': 'register-employer.html',
    'create-job': 'create-job.html',
    'candidate-profile': 'candidate-profile.html',
    'employer-profile': 'employer-profile.html',
    'membership-candidate': 'membership-candidate.html',
    'membership-employer': 'membership-employer.html'
};

const PUBLIC_PAGES = new Set([
    'landing.html',
    'index.html',
    'register-candidate.html',
    'register-employer.html'
]);

const PAGE_ROLES = {
    'candidate-dashboard.html': 'candidate',
    'employer-dashboard.html': 'employer',
    'candidate-profile.html': 'candidate',
    'employer-profile.html': 'employer',
    'membership-candidate.html': 'candidate',
    'membership-employer.html': 'employer',
    'create-job.html': 'employer'
};

const EDUCATION_MAP = {
    'high-school': 'High School',
    associate: 'Diploma',
    bachelor: 'Bachelors Degree',
    master: 'Masters Degree',
    phd: 'PhD',
    other: 'Diploma'
};

const EXPERIENCE_MAP = {
    '0-1': 0,
    '1-3': 2,
    '3-5': 4,
    '5-10': 7,
    '10+': 10
};

let currentUser = null;
let userType = null;
let activeApplyJobId = null;

function getCurrentPageKey() {
    const file = window.location.pathname.split('/').pop();
    return file || 'landing.html';
}

function getAuthToken() {
    const token = localStorage.getItem('authToken');
    if (!token || token === 'null' || token === 'undefined') {
        return null;
    }
    return token;
}

function clearSession() {
    localStorage.removeItem('authToken');
    localStorage.removeItem('refreshToken');
    localStorage.removeItem('currentUser');
    localStorage.removeItem('userType');
    localStorage.removeItem('candidateProfile');
    localStorage.removeItem('employerProfile');
    localStorage.removeItem('userName');
    localStorage.removeItem('userEmail');
    localStorage.removeItem('membership');
    localStorage.removeItem('membershipExpiry');
    localStorage.removeItem('redirectAfterSignIn');
    currentUser = null;
    userType = null;
}

async function tryRefreshToken() {
    const refreshToken = localStorage.getItem('refreshToken');
    if (!refreshToken || refreshToken === 'null' || refreshToken === 'undefined') {
        return false;
    }

    try {
        const data = await apiCall(
            '/auth/refresh',
            {
                method: 'POST',
                body: JSON.stringify({ refreshToken }),
                skipAuth: true
            },
            false
        );
        if (data?.accessToken) {
            localStorage.setItem('authToken', data.accessToken);
            if (data.refreshToken) {
                localStorage.setItem('refreshToken', data.refreshToken);
            }
            return true;
        }
    } catch {
        /* refresh failed */
    }
    return false;
}

async function apiCall(endpoint, options = {}, allowRetry = true) {
    const url = `${API_BASE_URL}${endpoint}`;
    const isFormData = options.body instanceof FormData;
    const headers = { ...options.headers };

    if (!isFormData && !headers['Content-Type']) {
        headers['Content-Type'] = 'application/json';
    }

    const token = getAuthToken();
    if (token && !options.skipAuth) {
        headers.Authorization = `Bearer ${token}`;
    }

    const response = await fetch(url, {
        ...options,
        headers,
        cache: 'no-store'
    });

    if (response.status === 204) {
        return null;
    }

    if (response.status === 401 && allowRetry && !options.skipAuth) {
        const refreshed = await tryRefreshToken();
        if (refreshed) {
            return apiCall(endpoint, options, false);
        }
        clearSession();
        if (!PUBLIC_PAGES.has(getCurrentPageKey())) {
            localStorage.setItem('redirectAfterSignIn', getCurrentPageKey());
            window.location.href = 'landing.html?open=signin';
        }
        throw new Error('Session expired. Please sign in again.');
    }

    if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.message || errorData.error || `HTTP Error: ${response.status}`);
    }

    const text = await response.text();
    if (!text) {
        return null;
    }

    return JSON.parse(text);
}

async function apiUpload(endpoint, formData) {
    return apiCall(endpoint, {
        method: 'POST',
        body: formData
    });
}

const authAPI = {
    signup: (email, password, role) =>
        apiCall('/auth/signup', {
            method: 'POST',
            body: JSON.stringify({ email, password, role }),
            skipAuth: true
        }),
    login: (email, password) =>
        apiCall('/auth/login', {
            method: 'POST',
            body: JSON.stringify({ email, password }),
            skipAuth: true
        }),
    logout: () => apiCall('/auth/logout', { method: 'POST' }),
    refresh: (refreshToken) =>
        apiCall('/auth/refresh', {
            method: 'POST',
            body: JSON.stringify({ refreshToken }),
            skipAuth: true
        })
};

const jobsAPI = {
    search: (params = {}) => {
        const query = new URLSearchParams();
        Object.entries(params).forEach(([key, value]) => {
            if (value !== undefined && value !== null && value !== '') {
                query.set(key, value);
            }
        });
        const qs = query.toString();
        return apiCall(`/jobs${qs ? `?${qs}` : ''}`);
    },
    getRecommendations: () => apiCall('/jobs/recommendations'),

    create: (jobData) =>
        apiCall('/jobs', {
            method: 'POST',
            body: JSON.stringify(jobData)
        }),
    delete: (jobId) => apiCall(`/jobs/${jobId}`, { method: 'DELETE' })
};

const applicationsAPI = {
    apply: (jobId) => apiCall(`/jobs/${jobId}/applications`, { method: 'POST' }),
    getForJob: (jobId) => apiCall(`/jobs/${jobId}/applications`),
    getForCandidate: () => apiCall('/applications/me'),
    updateStatus: (applicationId, status) =>
        apiCall(`/applications/${applicationId}`, {
            method: 'PATCH',
            body: JSON.stringify({ status })
        })
};

const profileAPI = {
    getMe: () => apiCall('/profile/me'),
    createCandidate: (profileData) =>
        apiCall('/profile/candidate', {
            method: 'POST',
            body: JSON.stringify(profileData)
        }),
    updateCandidate: (profileData) =>
        apiCall('/profile/candidate', {
            method: 'PUT',
            body: JSON.stringify(profileData)
        }),
    createEmployer: (profileData) =>
        apiCall('/profile/employer', {
            method: 'POST',
            body: JSON.stringify(profileData)
        }),
    updateEmployer: (profileData) =>
        apiCall('/profile/employer', {
            method: 'PUT',
            body: JSON.stringify(profileData)
        }),
    uploadResume: (file) => {
        const formData = new FormData();
        formData.append('file', file);
        return apiUpload('/profile/candidate/resume', formData);
    }
};

const candidatesAPI = {
    search: (params = {}) => {
        const query = new URLSearchParams();
        Object.entries(params).forEach(([key, value]) => {
            if (value !== undefined && value !== null && value !== '') {
                query.set(key, value);
            }
        });
        const qs = query.toString();
        return apiCall(`/candidates${qs ? `?${qs}` : ''}`);
    },
    getRecommendations: (jobId) => apiCall(`/candidates/recommendations/${jobId}`)
};

const titlesAPI = {
    search: (q) => apiCall(`/titles/search?q=${encodeURIComponent(q)}`)
};

const membershipAPI = {
    getStatus: () => apiCall('/membership'),
    upgrade: (payment) =>
        apiCall('/membership/upgrade', {
            method: 'POST',
            body: JSON.stringify(payment)
        }),
    cancel: () => apiCall('/membership/cancel', { method: 'POST' })
};

function getMembershipStatus() {
    return localStorage.getItem('membership') || 'free';
}

function setMembershipStatus(status, premiumExpiresAt) {
    localStorage.setItem('membership', status);
    if (status === 'member') {
        if (premiumExpiresAt) {
            localStorage.setItem('membershipExpiry', premiumExpiresAt);
            return;
        }
        // Fallback: if backend didn't provide an expiry, approximate next month.
        const now = new Date();
        const expiry = new Date(now.getFullYear(), now.getMonth() + 1, now.getDate(), now.getHours(), now.getMinutes(), now.getSeconds());
        localStorage.setItem('membershipExpiry', expiry.toISOString());
    } else {
        localStorage.removeItem('membershipExpiry');
    }
}

async function syncMembershipStatus() {
    if (!getAuthToken()) return false;
    try {
        const res = await membershipAPI.getStatus();
        if (res?.status) {
            setMembershipStatus(res.status, res.premiumExpiresAt);
            return true;
        }
        return false;
    } catch (err) {
        // Membership is best-effort; don't block the rest of the page.
        return false;
    }
}

function saveToLocalStorage() {
    if (currentUser) {
        localStorage.setItem('currentUser', JSON.stringify(currentUser));
    } else {
        localStorage.removeItem('currentUser');
    }
    if (userType) {
        localStorage.setItem('userType', userType);
    } else {
        localStorage.removeItem('userType');
    }
}

function loadFromLocalStorage() {
    const user = localStorage.getItem('currentUser');
    const type = localStorage.getItem('userType');

    if (user && user !== 'null' && user !== 'undefined') {
        try {
            currentUser = JSON.parse(user);
        } catch {
            currentUser = null;
        }
    } else {
        currentUser = null;
    }
    
    if (type && type !== 'null' && type !== 'undefined') {
        userType = type;
    } else {
        userType = null;
    }
}

async function fetchUserRole() {
    if (!getAuthToken()) {
        return null;
    }

    try {
        const profile = await profileAPI.getMe();
        const email = localStorage.getItem('userEmail') || currentUser?.email || '';

        if (profile && profile.companyName !== undefined) {
            userType = 'employer';
            currentUser = { email, name: profile.companyName };
            localStorage.setItem('employerProfile', JSON.stringify(profile));
        } else if (profile) {
            userType = 'candidate';
            currentUser = { email, name: profile.fullName || email };
            localStorage.setItem('candidateProfile', JSON.stringify(profile));
        }

        saveToLocalStorage();
        return userType;
    } catch {
        clearSession();
        return null;
    }
}

async function ensureAuth(expectedRole) {
    if (!getAuthToken()) {
        localStorage.setItem('redirectAfterSignIn', getCurrentPageKey());
        window.location.href = 'landing.html?open=signin';
        return false;
    }

    if (!userType) {
        await fetchUserRole();
    }

    if (!userType) {
        alert("Your account is authenticated, but no profile was found. Please register a new account with a different email, or run 'docker compose down -v' to reset the database.");
        clearSession();
        window.location.href = 'landing.html';
        return false;
    }

    if (expectedRole && userType !== expectedRole) {
        window.location.href = PAGE_HREF[userType === 'employer' ? 'employer-dashboard' : 'candidate-dashboard'];
        return false;
    }

    return true;
}

function normalizeList(data) {
    if (!data) return [];
    return Array.isArray(data) ? data : [];
}

function idsMatch(a, b) {
    if (a == null || b == null) return false;
    return String(a).toLowerCase() === String(b).toLowerCase();
}

const PAGE_INIT = {
    'landing.html': initLandingPage,
    'index.html': initLandingPage,
    'candidate-dashboard.html': initCandidateDashboardPage,
    'employer-dashboard.html': initEmployerDashboardPage,
    'register-candidate.html': initRegisterCandidatePage,
    'register-employer.html': initRegisterEmployerPage,
    'create-job.html': initCreateJobPage,
    'candidate-profile.html': initCandidateProfilePage,
    'employer-profile.html': initEmployerProfilePage,
    'membership-candidate.html': initMembershipCandidatePage,
    'membership-employer.html': initMembershipEmployerPage
};

document.addEventListener('DOMContentLoaded', async () => {
    loadFromLocalStorage();
    if (getAuthToken()) {
        const role = await fetchUserRole();
        if (!role) {
            clearSession();
        }
    } else {
        clearSession();
    }
    setupEventListeners();

    const page = getCurrentPageKey();
    const allowed = await guardPageAccess(page);
    if (!allowed) {
        return;
    }

    const init = PAGE_INIT[page];
    if (init) {
        await init();
    }
});

async function guardPageAccess(page) {
    if (PUBLIC_PAGES.has(page)) {
        return true;
    }

    const requiredRole = PAGE_ROLES[page];
    if (!requiredRole) {
        return true;
    }

    return ensureAuth(requiredRole);
}

async function logoutUser() {
    try {
        await authAPI.logout();
    } catch {
        /* proceed with local logout */
    }
    clearSession();
    saveToLocalStorage();
    window.location.href = 'landing.html';
}

function setupEventListeners() {
    document.getElementById('openSignInModal')?.addEventListener('click', (e) => {
        e.preventDefault();
        openSignInModal();
    });

    setupGlobalNavLinks();

    document.getElementById('openRegisterTypeModal')?.addEventListener('click', (e) => {
        e.preventDefault();
        openModal('registerTypeModal');
    });

    document.getElementById('openRegisterTypeFromSignIn')?.addEventListener('click', (e) => {
        e.preventDefault();
        closeSignInModal();
        openModal('registerTypeModal');
    });

    document.getElementById('openSignInFromRegister')?.addEventListener('click', (e) => {
        e.preventDefault();
        closeModal('registerTypeModal');
        openSignInModal();
    });

    document.querySelectorAll('[data-close-modal]').forEach((btn) => {
        btn.addEventListener('click', () => {
            const modalId = btn.getAttribute('data-close-modal');
            if (modalId === 'signinModal') {
                closeSignInModal();
            } else if (modalId) {
                closeModal(modalId);
            }
        });
    });

    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
            document.querySelectorAll('.modal.active').forEach((modal) => {
                modal.classList.remove('active');
            });
            document.body.style.overflow = '';
        }
    });

    document.addEventListener('click', (e) => {
        if (e.target === document.getElementById('signinModal')) {
            closeSignInModal();
        }

        if (e.target === document.getElementById('registerTypeModal')) {
            closeModal('registerTypeModal');
        }
    });
}

function setupGlobalNavLinks() {
    document.querySelectorAll('[data-nav]').forEach((el) => {
        el.addEventListener('click', (e) => {
            e.preventDefault();
            const pageKey = el.getAttribute('data-nav');
            const authRole = el.getAttribute('data-nav-role');
            if (authRole) {
                navigateWithAuth(authRole, pageKey);
            } else {
                navigateToPage(pageKey);
            }
        });
    });

    document.querySelectorAll('[data-go-register]').forEach((el) => {
        el.addEventListener('click', (e) => {
            e.preventDefault();
            goToRegisterPage(el.getAttribute('data-go-register'));
        });
    });

    document.querySelectorAll('[data-open-signin]').forEach((el) => {
        el.addEventListener('click', (e) => {
            e.preventDefault();
            openSignInOrRedirect();
        });
    });

    document.querySelectorAll('[data-nav-back]').forEach((el) => {
        el.addEventListener('click', (e) => {
            e.preventDefault();
            navigateBackFromAuthPage();
        });
    });

    document.querySelectorAll('[data-logout]').forEach((el) => {
        el.addEventListener('click', (e) => {
            e.preventDefault();
            logoutUser();
        });
    });
}

function navigateToPage(pageKey) {
    const href = PAGE_HREF[pageKey];
    if (href) {
        window.location.href = href;
    }
}

async function navigateWithAuth(requiredRole, pageKey) {
    const ok = await ensureAuth(requiredRole);
    if (ok) {
        navigateToPage(pageKey);
    }
}

async function navigateBackFromAuthPage() {
    if (getAuthToken()) {
        const role = await fetchUserRole();
        if (role === 'candidate') {
            window.location.href = PAGE_HREF['candidate-dashboard'];
            return;
        }
        if (role === 'employer') {
            window.location.href = PAGE_HREF['employer-dashboard'];
            return;
        }
    }
    navigateToPage('landing');
}

async function goToRegisterPage(role) {
    if (getAuthToken()) {
        const resolved = await fetchUserRole();
        if (resolved === role) {
            window.location.href = PAGE_HREF[`${role}-dashboard`];
            return;
        }
        if (resolved) {
            showErrorModal(
                'Already signed in',
                `You are signed in as a ${resolved}. Sign out before creating another account type.`
            );
            return;
        }
    }
    navigateToPage(role === 'employer' ? 'register-employer' : 'register-candidate');
}

function openSignInOrRedirect() {
    if (document.getElementById('signinModal')) {
        openSignInModal();
    } else {
        window.location.href = 'landing.html?open=signin';
    }
}

async function initLandingPage() {
    document.getElementById('heroFindWorkBtn')?.addEventListener('click', () => {
        checkAndNavigate('candidate', PAGE_HREF['candidate-dashboard']);
    });
    document.getElementById('heroPostJobBtn')?.addEventListener('click', () => {
        checkAndNavigate('employer', PAGE_HREF['employer-dashboard']);
    });
    document.getElementById('goRegisterCandidateBtn')?.addEventListener('click', (e) => {
        e.preventDefault();
        goToRegisterPage('candidate');
    });
    document.getElementById('goRegisterEmployerBtn')?.addEventListener('click', (e) => {
        e.preventDefault();
        goToRegisterPage('employer');
    });

    if (getAuthToken()) {
        const role = await fetchUserRole();
        if (!role) {
            clearSession();
        } else {
            updateLandingAuthState(role);
        }
    }

    const pageParams = new URLSearchParams(window.location.search);
    if (pageParams.get('open') === 'signin') {
        setTimeout(() => openSignInModal(), 0);
    }
}

function updateLandingAuthState(role) {
    const signInBtn = document.getElementById('openSignInModal');
    const getStartedBtn = document.getElementById('openRegisterTypeModal');
    if (!role) return;

    const dashboardKey = role === 'employer' ? 'employer-dashboard' : 'candidate-dashboard';
    const label = role === 'employer' ? 'Go to Employer Dashboard' : 'Go to Dashboard';

    if (signInBtn) {
        signInBtn.textContent = label;
        signInBtn.onclick = (e) => {
            e.preventDefault();
            navigateToPage(dashboardKey);
        };
    }

    if (getStartedBtn) {
        getStartedBtn.textContent = label;
        getStartedBtn.onclick = (e) => {
            e.preventDefault();
            navigateToPage(dashboardKey);
        };
    }
}

async function initRegisterCandidatePage() {
    setupRegisterPageNav();
    if (!getAuthToken()) return;
    const role = await fetchUserRole();
    if (role === 'candidate') {
        window.location.href = PAGE_HREF['candidate-dashboard'];
    } else if (role === 'employer') {
        window.location.href = PAGE_HREF['employer-dashboard'];
    }
}

async function initRegisterEmployerPage() {
    setupRegisterPageNav();
    if (!getAuthToken()) return;
    const role = await fetchUserRole();
    if (role === 'employer') {
        window.location.href = PAGE_HREF['employer-dashboard'];
    } else if (role === 'candidate') {
        window.location.href = PAGE_HREF['candidate-dashboard'];
    }
}

function setupRegisterPageNav() {
    /* data-nav-back and data-open-signin wired in setupGlobalNavLinks */
}

async function initMembershipCandidatePage() {
    await loadMembershipProfile('candidate');
    setupMembershipPage('candidate');
}

async function initMembershipEmployerPage() {
    await loadMembershipProfile('employer');
    setupMembershipPage('employer');
}

async function loadMembershipProfile(role) {
    try {
        const profile = await profileAPI.getMe();
        if (role === 'candidate') {
            window._candidateProfile = profile;
            localStorage.setItem('candidateProfile', JSON.stringify(profile));
            if (profile?.fullName) {
                localStorage.setItem('userName', profile.fullName);
            }
        } else {
            window._employerProfile = profile;
            localStorage.setItem('employerProfile', JSON.stringify(profile));
            if (profile?.companyName) {
                localStorage.setItem('userName', profile.companyName);
            }
        }
    } catch (err) {
        console.warn('Could not load profile for membership page:', err);
    }
}

function setupMembershipPage(role) {
    const profileKey = role === 'candidate' ? '_candidateProfile' : '_employerProfile';

    function refreshMembershipUI() {
        const status = getMembershipStatus();
        const el = document.getElementById('membershipStatus');
        if (el) el.textContent = status === 'member' ? 'Member' : 'Free';

        const note = document.getElementById('membershipNote');
        if (note) {
            note.textContent =
                status === 'member'
                    ? 'You have unlimited recommendations.'
                    : 'Free users see up to 10 recommendations.';
        }

        const cancelBtn = document.getElementById('cancelMembershipBtn');
        const becomeBtn = document.getElementById('becomeMemberBtn');
        const expiryEl = document.getElementById('membershipExpiry');

        if (status === 'member') {
            if (cancelBtn) cancelBtn.style.display = 'block';
            if (becomeBtn) becomeBtn.style.display = 'none';
            const expiry = localStorage.getItem('membershipExpiry');
            if (expiryEl && expiry) {
                const d = new Date(expiry);
                expiryEl.innerHTML = `<span class="expiry-label">Next billing date</span><span class="expiry-date">${d.toLocaleDateString()}</span>`;
            }
        } else {
            if (cancelBtn) cancelBtn.style.display = 'none';
            if (becomeBtn) becomeBtn.style.display = 'inline-block';
            if (expiryEl) expiryEl.textContent = '';
        }
    }

    const cancelMembershipModal = document.getElementById('cancelMembershipModal');
    const cancelMembershipBtn = document.getElementById('cancelMembershipBtn');
    const confirmCancelMembership = document.getElementById('confirmCancelMembership');
    const keepMembershipBtn = document.getElementById('keepMembershipBtn');
    const closeCancelMembershipModal = document.getElementById('closeCancelMembershipModal');

    const openCancelMembershipModal = () => {
        cancelMembershipModal?.classList.add('active');
        cancelMembershipModal?.setAttribute('aria-hidden', 'false');
    };
    const closeCancelMembershipModalFn = () => {
        cancelMembershipModal?.classList.remove('active');
        cancelMembershipModal?.setAttribute('aria-hidden', 'true');
    };

    cancelMembershipBtn?.addEventListener('click', openCancelMembershipModal);
    keepMembershipBtn?.addEventListener('click', closeCancelMembershipModalFn);
    closeCancelMembershipModal?.addEventListener('click', closeCancelMembershipModalFn);
    cancelMembershipModal?.addEventListener('click', (e) => {
        if (e.target === cancelMembershipModal) closeCancelMembershipModalFn();
    });

    confirmCancelMembership?.addEventListener('click', async () => {
        try {
            const res = await membershipAPI.cancel();
            setMembershipStatus(res?.status || 'free', res?.premiumExpiresAt);
            refreshMembershipUI();
            closeCancelMembershipModalFn();
            showToast('Membership cancelled.');
        } catch (err) {
            showErrorModal('Membership cancel failed', err.message);
        }
    });

    const paymentModal = document.getElementById('paymentModal');
    const closePaymentModal = document.getElementById('closePaymentModal');
    const payNowBtn = document.getElementById('payNowBtn');
    const cancelPaymentBtn = document.getElementById('cancelPaymentBtn');

    const openPaymentModal = () => {
        const profile = window[profileKey] || {};
        const defaultName =
            profile.fullName ||
            profile.companyName ||
            localStorage.getItem('userName') ||
            localStorage.getItem('userEmail') ||
            'Test User';
        const cardName = document.getElementById('cardName');
        if (cardName) cardName.value = defaultName;
        const cardNumber = document.getElementById('cardNumber');
        if (cardNumber) cardNumber.value = '4242 4242 4242 4242';
        const cardExpiry = document.getElementById('cardExpiry');
        if (cardExpiry) cardExpiry.value = '12/30';
        const cardCvc = document.getElementById('cardCvc');
        if (cardCvc) cardCvc.value = '123';

        paymentModal?.classList.add('active');
        paymentModal?.setAttribute('aria-hidden', 'false');
    };

    const closePaymentModalFn = () => {
        paymentModal?.classList.remove('active');
        paymentModal?.setAttribute('aria-hidden', 'true');
    };

    document.getElementById('becomeMemberBtn')?.addEventListener('click', openPaymentModal);
    closePaymentModal?.addEventListener('click', closePaymentModalFn);
    cancelPaymentBtn?.addEventListener('click', closePaymentModalFn);
    paymentModal?.addEventListener('click', (e) => {
        if (e.target === paymentModal) closePaymentModalFn();
    });

    payNowBtn?.addEventListener('click', async () => {
        payNowBtn.disabled = true;
        payNowBtn.textContent = 'Processing...';

        try {
            const payment = {
                cardName: document.getElementById('cardName')?.value || '',
                cardNumber: document.getElementById('cardNumber')?.value || '',
                cardExpiry: document.getElementById('cardExpiry')?.value || '',
                cardCvc: document.getElementById('cardCvc')?.value || ''
            };

            const res = await membershipAPI.upgrade(payment);
            setMembershipStatus(res?.status || 'free', res?.premiumExpiresAt);
            refreshMembershipUI();
            closePaymentModalFn();
            showToast('Membership activated.');
        } catch (err) {
            showErrorModal('Payment failed', err.message);
        } finally {
            payNowBtn.disabled = false;
            payNowBtn.textContent = 'Pay & Subscribe';
        }
    });

    syncMembershipStatus().finally(refreshMembershipUI);
}

async function checkAndNavigate(userRole, destination) {
    if (getAuthToken()) {
        await fetchUserRole();
    }

    if (userType === userRole) {
        window.location.href = destination;
        return;
    }

    if (getAuthToken() && userType && userType !== userRole) {
        showErrorModal(
            'Wrong account type',
            `You are signed in as a ${userType}. Please use the correct dashboard or sign out.`
        );
        return;
    }

    localStorage.setItem('redirectAfterSignIn', destination);
    openSignInOrRedirect();
}

function openSignInModal() {
    document.getElementById('signinModal')?.classList.add('active');
    document.body.style.overflow = 'hidden';
}

function closeSignInModal() {
    document.getElementById('signinModal')?.classList.remove('active');
    document.body.style.overflow = 'auto';
    const email = document.getElementById('signin-email');
    const password = document.getElementById('signin-password');
    if (email) email.value = '';
    if (password) password.value = '';
}

function handleSignIn(e) {
    e.preventDefault();
    const email = document.getElementById('signin-email').value;
    const password = document.getElementById('signin-password').value;

    authAPI
        .login(email, password)
        .then((response) => {
            localStorage.setItem('authToken', response.accessToken);
            localStorage.setItem('refreshToken', response.refreshToken);
            localStorage.setItem('userEmail', email);
            return fetchUserRole();
        })
        .then(() => {
            const redirectDest = localStorage.getItem('redirectAfterSignIn');
            saveToLocalStorage();
            closeSignInModal();
            showSuccessModal('Welcome back!', 'You have been signed in successfully.');

            const defaultDest =
                userType === 'employer'
                    ? PAGE_HREF['employer-dashboard']
                    : PAGE_HREF['candidate-dashboard'];
            const destination = redirectDest || defaultDest;
            localStorage.removeItem('redirectAfterSignIn');

            setTimeout(() => {
                window.location.href = destination;
            }, 1200);
        })
        .catch((error) => {
            showErrorModal('Sign In Failed', error.message || 'Invalid email or password');
        });
}

function handleRegisterCandidate(e) {
    e.preventDefault();
    const fullName = document.getElementById('candidate-fullname').value;
    const email = document.getElementById('candidate-email').value;
    const password = document.getElementById('candidate-password').value;
    const confirmPassword = document.getElementById('candidate-confirm-password').value;
    const phone = document.getElementById('candidate-contact').value;
    const education = EDUCATION_MAP[document.getElementById('candidate-education').value] || 'Bachelors Degree';
    const major = document.getElementById('candidate-field').value;
    const yearsOfExperience =
        EXPERIENCE_MAP[document.getElementById('candidate-experience').value] ?? 0;
    const skills = document
        .getElementById('candidate-skills')
        .value.split(',')
        .map((s) => s.trim())
        .filter(Boolean);
    const locationName = document.getElementById('candidate-location').value;

    if (password !== confirmPassword) {
        showErrorModal('Registration Failed', 'Passwords do not match. Please type the same password twice.');
        return;
    }

    authAPI
        .signup(email, password, 'candidate')
        .then(() => authAPI.login(email, password))
        .then((loginResponse) => {
            localStorage.setItem('authToken', loginResponse.accessToken);
            localStorage.setItem('refreshToken', loginResponse.refreshToken);
            localStorage.setItem('userEmail', email);
            currentUser = { name: fullName, email };
            userType = 'candidate';
            saveToLocalStorage();

            return profileAPI.createCandidate({
                fullName,
                phone,
                education,
                major,
                yearsOfExperience,
                skills,
                locationName
            });
        })
        .then(() => {
            showSuccessModal(
                'Account Created!',
                'Welcome to Intelligent Talent Matching Platform. Your account has been created successfully.'
            );
            setTimeout(() => {
                window.location.href = PAGE_HREF['candidate-dashboard'];
            }, 1200);
        })
        .catch((error) => {
            showErrorModal('Registration Failed', error.message || 'Unable to create account');
        });
}

function handleRegisterEmployer(e) {
    e.preventDefault();
    const companyName = document.getElementById('employer-company').value;
    const email = document.getElementById('employer-email').value;
    const password = document.getElementById('employer-password').value;
    const confirmPassword = document.getElementById('employer-confirm-password').value;
    const description = document.getElementById('employer-description').value;
    const website = document.getElementById('employer-website').value;

    if (password !== confirmPassword) {
        showErrorModal('Registration Failed', 'Passwords do not match. Please type the same password twice.');
        return;
    }

    authAPI
        .signup(email, password, 'employer')
        .then(() => authAPI.login(email, password))
        .then((loginResponse) => {
            localStorage.setItem('authToken', loginResponse.accessToken);
            localStorage.setItem('refreshToken', loginResponse.refreshToken);
            localStorage.setItem('userEmail', email);
            currentUser = { name: companyName, email };
            userType = 'employer';
            saveToLocalStorage();

            return profileAPI.createEmployer({
                companyName,
                description,
                website
            });
        })
        .then(() => {
            showSuccessModal(
                'Account Created!',
                'Welcome to Intelligent Talent Matching Platform. Your company account has been created.'
            );
            setTimeout(() => {
                window.location.href = PAGE_HREF['employer-dashboard'];
            }, 1200);
        })
        .catch((error) => {
            showErrorModal('Registration Failed', error.message || 'Unable to create account');
        });
}

async function initCandidateDashboardPage() {
    profileAPI
        .getMe()
        .then((profile) => {
            const heading = document.querySelector('.candidate-search-copy h1');
            if (heading && profile?.fullName) {
                heading.textContent = `Welcome back, ${profile.fullName}`;
            }
        })
        .catch(() => { });

    setupCandidateDashboardControls();
    setupCandidateJobTitleSearch();
    await syncMembershipStatus();
    renderJobsGrid();
    renderApplications();
}

function setupCandidateJobTitleSearch() {
    const searchInput = document.getElementById('searchJobs');
    if (!searchInput) return;

    let container = document.getElementById('job-title-suggestions');
    if (!container) {
        container = document.createElement('div');
        container.id = 'job-title-suggestions';
        container.className = 'suggestions-dropdown';
        searchInput.parentElement?.appendChild(container);
    }

    let debounceTimer;
    let selectedIndex = -1;
    let currentResults = [];

    const hideSuggestions = () => {
        container.classList.remove('active');
        selectedIndex = -1;
        currentResults = [];
    };

    const renderSuggestions = (titles) => {
        currentResults = titles;
        if (titles.length === 0) {
            hideSuggestions();
            return;
        }
        container.innerHTML = titles
            .map(
                (t, i) =>
                    `<div class="suggestion-item" data-index="${i}" data-title="${escapeHtml(t.title)}">${escapeHtml(t.title)}</div>`
            )
            .join('');
        container.classList.add('active');
        selectedIndex = -1;
    };

    searchInput.addEventListener('input', () => {
        clearTimeout(debounceTimer);
        const q = searchInput.value.trim();
        if (q.length < 2) {
            hideSuggestions();
            return;
        }
        debounceTimer = setTimeout(() => {
            titlesAPI
                .search(q)
                .then((titles) => {
                    const list = normalizeList(titles);
                    renderSuggestions(list);
                })
                .catch(() => {
                    hideSuggestions();
                });
        }, 300);
    });

    searchInput.addEventListener('keydown', (e) => {
        const items = container.querySelectorAll('.suggestion-item');
        if (items.length === 0) return;

        if (e.key === 'ArrowDown') {
            e.preventDefault();
            selectedIndex = Math.min(selectedIndex + 1, items.length - 1);
            items.forEach((el, i) => el.classList.toggle('highlighted', i === selectedIndex));
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            selectedIndex = Math.max(selectedIndex - 1, -1);
            items.forEach((el, i) => el.classList.toggle('highlighted', i === selectedIndex));
        } else if (e.key === 'Enter' && selectedIndex >= 0) {
            e.preventDefault();
            const selected = currentResults[selectedIndex];
            if (selected) {
                searchInput.value = selected.title;
                hideSuggestions();
                const searchBtn = document.querySelector('.candidate-search-form .search-btn');
                searchBtn?.click();
            }
        } else if (e.key === 'Escape') {
            hideSuggestions();
        }
    });

    container.addEventListener('click', (e) => {
        const item = e.target.closest('.suggestion-item');
        if (!item) return;
        const title = item.dataset.title;
        if (title) {
            searchInput.value = title;
            hideSuggestions();
            const searchBtn = document.querySelector('.candidate-search-form .search-btn');
            searchBtn?.click();
        }
    });

    document.addEventListener('click', (e) => {
        if (!container.contains(e.target) && e.target !== searchInput) {
            hideSuggestions();
        }
    });
}

function setupCandidateDashboardControls() {
    const searchJobsInput = document.getElementById('searchJobs');
    const searchLocationInput = document.getElementById('searchLocation');
    const searchJobsButton = document.querySelector('.candidate-search-form .search-btn');

    const runSearch = () => {
        const suggestions = document.getElementById('job-title-suggestions');
        if (suggestions?.classList.contains('active')) return;
        const q = searchJobsInput?.value.trim();
        const location = searchLocationInput?.value.trim();
        const oldFilters = window.jobFilters || {};
        window.jobFilters = {};
        if (q) window.jobFilters.q = q;
        if (location) window.jobFilters.locationName = location;
        if (oldFilters.workMode) {
            window.jobFilters.workMode = oldFilters.workMode;
        }
        renderJobsGrid();
    };

    searchJobsInput?.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') runSearch();
    });
    searchLocationInput?.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') runSearch();
    });
    searchJobsButton?.addEventListener('click', runSearch);

    const jobFilterModal = document.getElementById('jobFilterModal');
    const openJobFilterBtn = document.getElementById('openJobFilterBtn');
    const closeJobFilterModal = document.getElementById('closeJobFilterModal');
    const applyJobFiltersBtn = document.getElementById('applyJobFilters');
    const clearJobFiltersBtn = document.getElementById('clearJobFilters');

    const openJobFilter = () => {
        jobFilterModal?.classList.add('active');
        jobFilterModal?.setAttribute('aria-hidden', 'false');
    };
    const closeJobFilter = () => {
        jobFilterModal?.classList.remove('active');
        jobFilterModal?.setAttribute('aria-hidden', 'true');
    };

    openJobFilterBtn?.addEventListener('click', openJobFilter);
    closeJobFilterModal?.addEventListener('click', closeJobFilter);
    jobFilterModal?.addEventListener('click', (e) => {
        if (e.target === jobFilterModal) closeJobFilter();
    });

    applyJobFiltersBtn?.addEventListener('click', () => {
        window.jobFilters = window.jobFilters || {};
        const location = document.getElementById('filterLocation')?.value.trim();
        const workMode = document.getElementById('filterWorkMode')?.value;
        if (location) {
            window.jobFilters.locationName = location;
        } else {
            delete window.jobFilters.locationName;
        }
        if (workMode) {
            window.jobFilters.workMode = workMode;
        } else {
            delete window.jobFilters.workMode;
        }
        closeJobFilter();
        renderJobsGrid();
    });

    clearJobFiltersBtn?.addEventListener('click', () => {
        window.jobFilters = null;
        const loc = document.getElementById('filterLocation');
        const mode = document.getElementById('filterWorkMode');
        if (loc) loc.value = '';
        if (mode) mode.value = '';
        if (searchJobsInput) searchJobsInput.value = '';
        if (searchLocationInput) searchLocationInput.value = '';
        closeJobFilter();
        renderJobsGrid();
    });

    setupApplyModal();
}

function setupApplyModal() {
    const applyModal = document.getElementById('applyModal');
    const confirmApplyBtn = document.getElementById('confirmApplyBtn');
    const closeApplyModalBtn = document.getElementById('closeApplyModal');
    const cancelApplyBtn = document.getElementById('cancelApplyBtn');

    const closeApplyModal = () => {
        applyModal?.classList.remove('active');
        applyModal?.setAttribute('aria-hidden', 'true');
        activeApplyJobId = null;
    };

    closeApplyModalBtn?.addEventListener('click', closeApplyModal);
    cancelApplyBtn?.addEventListener('click', closeApplyModal);
    applyModal?.addEventListener('click', (e) => {
        if (e.target === applyModal) closeApplyModal();
    });

    confirmApplyBtn?.addEventListener('click', () => {
        if (!activeApplyJobId) return;

        confirmApplyBtn.disabled = true;
        applicationsAPI
            .apply(activeApplyJobId)
            .then(() => {
                showToast('Application submitted successfully!');
                closeApplyModal();
                renderApplications();
            })
            .catch((err) => {
                showErrorModal('Application Failed', err.message || 'Could not submit application');
            })
            .finally(() => {
                confirmApplyBtn.disabled = false;
            });
    });
}

function openApplyModalForJob(job) {
    const applyModal = document.getElementById('applyModal');
    if (!applyModal || !job) return;

    activeApplyJobId = job.id;
    document.getElementById('applyModalTitle').textContent = job.title || 'Apply to Job';
    document.getElementById('applyModalSubtitle').textContent =
        'Review the role details and submit your application.';
    document.getElementById('applyModalCompany').textContent = `Company: ${job.companyName || job.companyId || '—'}`;
    document.getElementById('applyModalLocation').textContent = `Location: ${job.locationName || 'Not listed'}`;
    document.getElementById('applyModalWorkMode').textContent = `Work mode: ${job.workMode || 'Not listed'}`;
    document.getElementById('applyModalExperience').textContent = `Experience: ${job.yearsOfExperience ?? 0} years`;
    document.getElementById('applyModalSummary').textContent = job.description || '';

    applyModal.classList.add('active');
    applyModal.setAttribute('aria-hidden', 'false');
}

function buildJobSearchParams() {
    const params = { ...(window.jobFilters || {}) };
    const q = document.getElementById('searchJobs')?.value.trim();
    const location = document.getElementById('searchLocation')?.value.trim();
    if (q) {
        params.q = q;
    } else {
        delete params.q;
    }
    if (location) {
        params.locationName = location;
    } else {
        delete params.locationName;
    }
    return params;
}

function buildEmployerCandidateSearchParams() {
    const params = { ...(window.candidateFilters || {}) };
    const q = document.getElementById('searchCandidates')?.value.trim();
    const skills = document.getElementById('searchSkills')?.value.trim();
    if (q) {
        params.q = q;
    } else {
        delete params.q;
    }
    if (skills) {
        params.skills = skills;
    } else {
        delete params.skills;
    }
    return params;
}

function renderJobsGrid() {
    const grid =
        document.getElementById('jobsGrid') ||
        document.getElementById('candidateJobList');
    if (!grid) return;

    grid.innerHTML = '<p style="text-align:center;color:var(--gray-600)">Loading jobs...</p>';

    const params = buildJobSearchParams();
    const hasFilters = Object.keys(params).length > 0;
    const fetcher = hasFilters
        ? jobsAPI.search(params)
        : jobsAPI.getRecommendations().then((jobs) => {
              const list = normalizeList(jobs);
              if (list.length > 0) {
                  return list;
              }
              return jobsAPI.search({});
          });

    fetcher
        .then((jobs) => {
            const list = normalizeList(jobs);
            if (list.length === 0) {
                grid.innerHTML =
                    '<p style="text-align:center;color:var(--gray-600)">No jobs available.</p>';
                return;
            }

            const membership = getMembershipStatus();
            const visibleJobs = membership === 'member' ? list : list.slice(0, 10);

            grid.innerHTML = visibleJobs
                .map(
                    (job) => `
                <div class="candidate-job-card" data-job-id="${job.id}" role="button" tabindex="0">
                    <h4>${escapeHtml(job.title || 'Untitled')}</h4>
                    <p>${escapeHtml(job.companyName || job.companyId || 'Company')} · ${escapeHtml(job.locationName || job.workMode || '')}</p>
                    <p class="apply-hint">${escapeHtml((job.requiredSkills || []).slice(0, 3).join(', '))}</p>
                    <button type="button" class="btn-primary-small apply-job-btn" data-job-id="${job.id}">Apply</button>
                </div>
            `
                )
                .join('');

            grid.querySelectorAll('.candidate-job-card, .apply-job-btn').forEach((el) => {
                const jobId = el.dataset.jobId;
                const job = visibleJobs.find((j) => idsMatch(j.id, jobId));
                const open = () => openApplyModalForJob(job);
                el.addEventListener('click', (e) => {
                    if (e.target.classList.contains('apply-job-btn')) {
                        e.stopPropagation();
                    }
                    open();
                });
                el.addEventListener('keydown', (e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        open();
                    }
                });
            });
        })
        .catch((err) => {
            console.error('Failed to load jobs:', err);
            grid.innerHTML =
                '<p style="text-align:center;color:var(--gray-600)">Unable to load jobs. Is the API running at localhost:8000?</p>';
        });
}

function escapeHtml(str) {
    return String(str)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}

function renderApplications() {
    const container =
        document.getElementById('applicationsContainer') ||
        document.getElementById('applicationsList');
    if (!container) return;

    container.innerHTML = '<p style="text-align:center;color:var(--gray-600)">Loading applications...</p>';

    applicationsAPI
        .getForCandidate()
        .then((list) => {
            const apps = normalizeList(list);
            if (apps.length === 0) {
                container.innerHTML = '<div class="empty-state-inline">No applications yet.</div>';
                return;
            }

            container.innerHTML = apps
                .map(
                    (app) => `
                <div class="application-item application-item-candidate" data-application-id="${app.id}">
                    <div class="app-header">
                        <h4>${escapeHtml(app.job?.title || app.jobTitle || 'Job')}</h4>
                        <span class="app-status status-${app.status}">${capitalizeStatus(app.status)}</span>
                    </div>
                    <p class="app-company">${escapeHtml(app.job?.companyName || app.company || '')}</p>
                    <p class="app-date">Applied ${new Date(app.createdAt || Date.now()).toLocaleDateString()}</p>
                    ${app.status === 'pending'
                            ? `<button type="button" class="btn-grey btn-small withdraw-app-btn" data-application-id="${app.id}">Withdraw</button>`
                            : ''
                        }
                </div>
            `
                )
                .join('');

            container.querySelectorAll('.withdraw-app-btn').forEach((btn) => {
                btn.addEventListener('click', () => {
                    const applicationId = btn.dataset.applicationId;
                    if (!applicationId || !confirm('Withdraw this application?')) return;
                    applicationsAPI
                        .updateStatus(applicationId, 'withdrawn')
                        .then(() => {
                            showToast('Application withdrawn.');
                            renderApplications();
                        })
                        .catch((err) => showErrorModal('Withdraw Failed', err.message));
                });
            });
        })
        .catch((err) => {
            console.error('Error loading applications:', err);
            container.innerHTML =
                '<p style="text-align:center;color:var(--gray-600)">Unable to load applications.</p>';
        });
}

async function initEmployerDashboardPage() {
    ensureApplicantsModal();
    profileAPI
        .getMe()
        .then((profile) => {
            const heading = document.querySelector('.candidate-search-copy h1');
            if (heading && profile?.companyName) {
                heading.textContent = `Welcome back, ${profile.companyName}`;
            }
        })
        .catch(() => { });

    setupEmployerDashboardControls();
    renderCandidatesGrid();
    renderEmployerJobListings();
}

function setupEmployerDashboardControls() {
    const searchCandidatesInput = document.getElementById('searchCandidates');
    const searchLocationEmpInput = document.getElementById('searchLocationEmp');
    const searchSkillsInput = document.getElementById('searchSkills');
    const searchCandidatesBtn = document.querySelector('.candidate-search-form .search-btn');

    const runSearch = () => {
        window.candidateFilters = buildEmployerCandidateSearchParams();
        window._candidateLocationFilter = searchLocationEmpInput?.value.trim().toLowerCase() || '';
        renderCandidatesGrid();
    };

    searchCandidatesInput?.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') runSearch();
    });
    searchLocationEmpInput?.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') runSearch();
    });
    searchSkillsInput?.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') runSearch();
    });
    searchCandidatesBtn?.addEventListener('click', runSearch);

    const candidateFilterModal = document.getElementById('candidateFilterModal');
    const openCandidateFilterBtn = document.getElementById('openCandidateFilterBtn');
    const closeCandidateFilterModalBtn = document.getElementById('closeCandidateFilterModal');
    const applyCandidateFiltersBtn = document.getElementById('applyCandidateFilters');
    const clearCandidateFiltersBtn = document.getElementById('clearCandidateFilters');

    const openCandidateFilter = () => {
        candidateFilterModal?.classList.add('active');
        candidateFilterModal?.setAttribute('aria-hidden', 'false');
    };
    const closeCandidateFilter = () => {
        candidateFilterModal?.classList.remove('active');
        candidateFilterModal?.setAttribute('aria-hidden', 'true');
    };

    openCandidateFilterBtn?.addEventListener('click', openCandidateFilter);
    closeCandidateFilterModalBtn?.addEventListener('click', closeCandidateFilter);
    candidateFilterModal?.addEventListener('click', (e) => {
        if (e.target === candidateFilterModal) closeCandidateFilter();
    });

    applyCandidateFiltersBtn?.addEventListener('click', () => {
        window.candidateFilters = window.candidateFilters || {};
        const skillsRaw = document.getElementById('candidateFilterSkills')?.value.trim();
        if (skillsRaw) {
            window.candidateFilters.skills = skillsRaw;
        } else {
            delete window.candidateFilters.skills;
        }
        window._candidateLocationFilter =
            document.getElementById('candidateFilterLocation')?.value.trim().toLowerCase() || '';
        closeCandidateFilter();
        renderCandidatesGrid();
    });

    clearCandidateFiltersBtn?.addEventListener('click', () => {
        window.candidateFilters = null;
        window._candidateLocationFilter = '';
        const loc = document.getElementById('candidateFilterLocation');
        const skills = document.getElementById('candidateFilterSkills');
        if (loc) loc.value = '';
        if (skills) skills.value = '';
        if (searchCandidatesInput) searchCandidatesInput.value = '';
        if (searchLocationEmpInput) searchLocationEmpInput.value = '';
        if (searchSkillsInput) searchSkillsInput.value = '';
        closeCandidateFilter();
        renderCandidatesGrid();
    });
}

function ensureApplicantsModal() {
    if (document.getElementById('applicantsModal')) return;

    const modal = document.createElement('div');
    modal.id = 'applicantsModal';
    modal.className = 'modal';
    modal.setAttribute('aria-hidden', 'true');
    modal.innerHTML = `
        <div class="modal-content" role="dialog" aria-modal="true">
            <div class="modal-header">
                <h2 id="applicantsModalTitle">Applicants</h2>
                <button type="button" class="modal-close" id="closeApplicantsModal">&times;</button>
            </div>
            <div id="applicantsModalBody"></div>
        </div>
    `;

    document.body.appendChild(modal);
    document.getElementById('closeApplicantsModal')?.addEventListener('click', closeApplicantsModal);
    modal.addEventListener('click', (e) => {
        if (e.target === modal) closeApplicantsModal();
    });
}

function closeApplicantsModal() {
    const modal = document.getElementById('applicantsModal');
    modal?.classList.remove('active');
    modal?.setAttribute('aria-hidden', 'true');
}

function openApplicantsModal(jobId, jobTitle) {
    const modal = document.getElementById('applicantsModal');
    const body = document.getElementById('applicantsModalBody');
    const title = document.getElementById('applicantsModalTitle');
    if (!modal || !body) return;

    title.textContent = `Applicants — ${jobTitle || 'Job'}`;
    body.innerHTML = '<p>Loading applicants...</p>';
    modal.classList.add('active');
    modal.setAttribute('aria-hidden', 'false');

    applicationsAPI
        .getForJob(jobId)
        .then((apps) => {
            const list = normalizeList(apps);
            if (list.length === 0) {
                body.innerHTML = '<p class="empty-state-inline">No applications yet.</p>';
                return;
            }

            body.innerHTML = list
                .map((row) => {
                    const candidate = row.candidate || {};
                    const appId = row.id;
                    const status = row.status || 'pending';
                    return `
                <div class="application-item" style="margin-bottom:1rem">
                    <strong>${escapeHtml(candidate.fullName || 'Candidate')}</strong>
                    <p>${escapeHtml((candidate.skills || []).slice(0, 5).join(', '))}</p>
                    <p>Status: ${escapeHtml(capitalizeStatus(status))}</p>
                    ${status === 'pending'
                            ? `<div class="form-row">
                        <button type="button" class="btn-accent btn-small app-status-btn" data-app-id="${appId}" data-status="accepted">Accept</button>
                        <button type="button" class="btn-danger btn-small app-status-btn" data-app-id="${appId}" data-status="rejected">Reject</button>
                       </div>`
                            : ''
                        }
                </div>`;
                })
                .join('');

            body.querySelectorAll('.app-status-btn').forEach((btn) => {
                btn.addEventListener('click', () => {
                    const applicationId = btn.dataset.appId;
                    const status = btn.dataset.status;
                    applicationsAPI
                        .updateStatus(applicationId, status)
                        .then(() => {
                            showToast(`Application ${status}.`);
                            openApplicantsModal(jobId, jobTitle);
                        })
                        .catch((err) => showErrorModal('Update Failed', err.message));
                });
            });
        })
        .catch((err) => {
            body.innerHTML = `<p>${escapeHtml(err.message)}</p>`;
        });
}

async function renderEmployerJobListings() {
    const container = document.getElementById('employerJobList');
    if (!container) return;

    container.innerHTML = '<p class="empty-state-inline">Loading listings...</p>';

    try {
        const [profile, jobs] = await Promise.all([profileAPI.getMe(), jobsAPI.search()]);
        const companyId = profile?.id ?? null;
        const list = normalizeList(jobs).filter(
            (job) => !companyId || idsMatch(job.companyId, companyId)
        );
        if (list.length === 0) {
            container.innerHTML = '<p class="empty-state-inline">No listings yet.</p>';
            window._employerPrimaryJobId = null;
            return;
        }

        window._employerPrimaryJobId = list[0].id;
        container.innerHTML = list
            .map(
                (job) => `
                <div class="application-item" data-job-id="${job.id}">
                    <strong>${escapeHtml(job.title || 'Untitled')}</strong>
                    <p>${escapeHtml(job.workMode || '')} ${job.locationName ? "·" : ""} ${escapeHtml(job.locationName || '')}</p>
                    <div class="form-row">
                        <button type="button" class="btn-grey btn-small select-job-btn" data-job-id="${job.id}">Show matches</button>
                        <button type="button" class="btn-accent btn-small view-applicants-btn" data-job-id="${job.id}" data-job-title="${escapeHtml(job.title || '')}">Applicants</button>
                        <button type="button" class="btn-danger btn-small delete-job-btn" data-job-id="${job.id}">Delete</button>
                    </div>
                </div>
            `
            )
            .join('');

        container.querySelectorAll('.view-applicants-btn').forEach((btn) => {
            btn.addEventListener('click', () => {
                openApplicantsModal(btn.dataset.jobId, btn.dataset.jobTitle);
            });
        });

        container.querySelectorAll('.select-job-btn').forEach((btn) => {
            btn.addEventListener('click', () => {
                window._employerPrimaryJobId = btn.dataset.jobId;
                showToast('Showing candidate matches for this job.');
                renderCandidatesGrid();
            });
        });

        container.querySelectorAll('.delete-job-btn').forEach((btn) => {
            btn.addEventListener('click', () => {
                const jobId = btn.dataset.jobId;
                if (!jobId || !confirm('Deactivate this job listing?')) return;
                jobsAPI
                    .delete(jobId)
                    .then(() => {
                        showToast('Job deactivated.');
                        renderEmployerJobListings();
                    })
                    .catch((err) => showErrorModal('Delete Failed', err.message));
            });
        });

        renderCandidatesGrid();
    } catch {
        container.innerHTML = '<p class="empty-state-inline">Unable to load job listings.</p>';
    }
}

function renderCandidatesGrid() {
    const grid =
        document.getElementById('candidatesGrid') ||
        document.getElementById('employerCandidateList');
    if (!grid) return;

    grid.innerHTML = '<p style="text-align:center;color:var(--gray-600)">Loading candidates...</p>';

    const params = buildEmployerCandidateSearchParams();
    const useRecommendations =
        window._employerPrimaryJobId && !params.q && !params.skills && !params.minExperience && !params.education;
    const fetcher = useRecommendations
        ? candidatesAPI.getRecommendations(window._employerPrimaryJobId)
        : candidatesAPI.search(params);

    fetcher
        .then((candidates) => {
            let list = normalizeList(candidates);
            const locFilter = window._candidateLocationFilter;
            if (locFilter) {
                list = list.filter((c) =>
                    (c.locationName || '').toLowerCase().includes(locFilter)
                );
            }

            if (list.length === 0) {
                grid.innerHTML =
                    '<p style="text-align:center;color:var(--gray-600)">No candidates matched your search.</p>';
                return;
            }

            grid.innerHTML = list
                .map(
                    (c) => `
                <div class="employer-candidate-card" data-name="${escapeHtml(c.fullName || '')}" data-skills="${escapeHtml((c.skills || []).join(','))}" data-location="${escapeHtml(c.locationName || '')}">
                    <h4>${escapeHtml(c.fullName || 'Candidate')}</h4>
                    <p>${escapeHtml(c.education || '')} · ${escapeHtml(String(c.yearsOfExperience ?? 0))} yrs</p>
                    <p>${escapeHtml((c.skills || []).slice(0, 5).join(', '))}</p>
                    <p>${escapeHtml(c.locationName || '')}</p>
                </div>
            `
                )
                .join('');
        })
        .catch((err) => {
            console.error('Failed to load candidates:', err);
            grid.innerHTML =
                '<p style="text-align:center;color:var(--gray-600)">Unable to load candidates.</p>';
        });
}

function setupCreateJobTitleSearch() {
    const titleInput = document.getElementById('job-title');
    const standardIdInput = document.getElementById('job-standard-title-id');
    if (!titleInput) return;

    let datalist = document.getElementById('job-title-suggestions');
    if (!datalist) {
        datalist = document.createElement('datalist');
        datalist.id = 'job-title-suggestions';
        titleInput.setAttribute('list', 'job-title-suggestions');
        titleInput.parentElement?.appendChild(datalist);
    }

    let debounceTimer;
    titleInput.addEventListener('input', () => {
        clearTimeout(debounceTimer);
        const q = titleInput.value.trim();
        if (q.length < 2) {
            datalist.innerHTML = '';
            return;
        }
        debounceTimer = setTimeout(() => {
            titlesAPI
                .search(q)
                .then((titles) => {
                    const list = normalizeList(titles);
                    datalist.innerHTML = list
                        .map(
                            (t) =>
                                `<option value="${escapeHtml(t.title)}" data-id="${t.id}"></option>`
                        )
                        .join('');
                })
                .catch(() => {
                    datalist.innerHTML = '';
                });
        }, 300);
    });

    titleInput.addEventListener('change', () => {
        const match = Array.from(datalist.options).find((opt) => opt.value === titleInput.value);
        if (match && standardIdInput && match.dataset.id) {
            standardIdInput.value = match.dataset.id;
        }
    });
}

async function initCreateJobPage() {
    const form = document.getElementById('createJobForm');
    setupCreateJobTitleSearch();
    const cancelConfirmModal = document.getElementById('cancelConfirmModal');
    const cancelCreateJobBtn = document.getElementById('cancelCreateJob');
    const confirmCancelLeaveBtn = document.getElementById('confirmCancelLeave');
    const keepEditingBtn = document.getElementById('keepEditingBtn');
    const cancelModalCloseBtn = document.getElementById('cancelModalCloseBtn');

    const collectJobPayload = () => {
        const title = document.getElementById('job-title').value.trim();
        const standardTitleIdRaw = document.getElementById('job-standard-title-id').value.trim();
        const description = document.getElementById('job-description').value.trim();
        const requiredEducation = document.getElementById('job-education').value;
        const workMode = document.getElementById('job-work-mode').value;
        const yearsOfExperienceRaw = document.getElementById('job-experience').value.trim();
        const requiredSkillsRaw = document.getElementById('job-skills').value;
        const locationName = document.getElementById('job-location-name').value.trim();
        const latitudeRaw = document.getElementById('job-latitude').value.trim();
        const longitudeRaw = document.getElementById('job-longitude').value.trim();

        const payload = { title, description, requiredEducation, workMode };

        if (standardTitleIdRaw !== '') {
            payload.standardTitleId = parseInt(standardTitleIdRaw, 10);
        }

        payload.requiredSkills = requiredSkillsRaw
            .split(',')
            .map((skill) => skill.trim())
            .filter(Boolean);

        if (yearsOfExperienceRaw !== '') {
            payload.yearsOfExperience = parseInt(yearsOfExperienceRaw, 10);
        }
        if (locationName !== '') payload.locationName = locationName;
        if (latitudeRaw !== '') payload.latitude = parseFloat(latitudeRaw);
        if (longitudeRaw !== '') payload.longitude = parseFloat(longitudeRaw);

        return payload;
    };

    form?.addEventListener('submit', async (event) => {
        event.preventDefault();
        try {
            await jobsAPI.create(collectJobPayload());
            showToast('Job created successfully.');
            window.location.href = PAGE_HREF['employer-dashboard'];
        } catch (error) {
            showErrorModal('Unable to create job', error.message);
        }
    });

    const openCancelConfirmModal = () => {
        cancelConfirmModal?.classList.add('active');
        cancelConfirmModal?.setAttribute('aria-hidden', 'false');
    };
    const closeCancelConfirmModal = () => {
        cancelConfirmModal?.classList.remove('active');
        cancelConfirmModal?.setAttribute('aria-hidden', 'true');
    };

    cancelCreateJobBtn?.addEventListener('click', openCancelConfirmModal);
    keepEditingBtn?.addEventListener('click', closeCancelConfirmModal);
    cancelModalCloseBtn?.addEventListener('click', closeCancelConfirmModal);
    confirmCancelLeaveBtn?.addEventListener('click', () => {
        window.location.href = PAGE_HREF['employer-dashboard'];
    });
    cancelConfirmModal?.addEventListener('click', (event) => {
        if (event.target === cancelConfirmModal) closeCancelConfirmModal();
    });
}

function setupCandidateResumeUpload() {
    const uploadBtn = document.getElementById('uploadResumeBtn');
    const fileInput = document.getElementById('resumeUpload');
    const resumeUrlEl = document.getElementById('resumeFileUrl');
    if (!uploadBtn || !fileInput) return;

    uploadBtn.addEventListener('click', async () => {
        const file = fileInput.files?.[0];
        if (!file) {
            showErrorModal('Resume', 'Please choose a PDF or DOCX file.');
            return;
        }
        uploadBtn.disabled = true;
        try {
            const result = await profileAPI.uploadResume(file);
            if (resumeUrlEl && result?.resumeFileUrl) {
                resumeUrlEl.innerHTML = `<a href="${escapeHtml(result.resumeFileUrl)}" target="_blank" rel="noopener">View resume</a>`;
            }
            showToast('Resume uploaded.');
            await loadCandidateProfileUi();
        } catch (err) {
            showErrorModal('Upload Failed', err.message);
        } finally {
            uploadBtn.disabled = false;
        }
    });
}

async function initCandidateProfilePage() {
    await loadCandidateProfileUi();
    setupProfileEditHandlers('candidate');
    setupCandidateResumeUpload();
}

async function initEmployerProfilePage() {
    await loadEmployerProfileUi();
    setupProfileEditHandlers('employer');
}

async function loadCandidateProfileUi() {
    try {
        const profile =
            (await profileAPI.getMe()) ||
            JSON.parse(localStorage.getItem('candidateProfile') || '{}');
        document.getElementById('pf-fullName').textContent = profile.fullName || '—';
        document.getElementById('pf-email').textContent =
            localStorage.getItem('userEmail') || currentUser?.email || '—';
        document.getElementById('pf-phone').textContent = profile.phone || '—';
        document.getElementById('pf-education').textContent = profile.education || '—';
        document.getElementById('pf-yearsOfExperience').textContent =
            profile.yearsOfExperience ?? '—';
        document.getElementById('pf-skills').textContent = (profile.skills || []).join(', ');
        document.getElementById('pf-locationName').textContent = profile.locationName || '—';
        const resumeUrlEl = document.getElementById('resumeFileUrl');
        if (resumeUrlEl) {
            resumeUrlEl.innerHTML = profile.resumeFileUrl
                ? `<a href="${escapeHtml(profile.resumeFileUrl)}" target="_blank" rel="noopener">View resume</a>`
                : 'No resume uploaded';
        }
        await syncMembershipStatus();
        updateMembershipDisplay();
        window._candidateProfile = profile;
    } catch {
        showToast('Could not load profile from API');
    }
}

async function loadEmployerProfileUi() {
    try {
        const profile =
            (await profileAPI.getMe()) ||
            JSON.parse(localStorage.getItem('employerProfile') || '{}');
        document.getElementById('pf-companyName').textContent = profile.companyName || '—';
        document.getElementById('pf-description').textContent = profile.description || '—';
        document.getElementById('pf-website').textContent = profile.website || '—';
        document.getElementById('pf-email').textContent =
            localStorage.getItem('userEmail') || currentUser?.email || '—';
        await syncMembershipStatus();
        updateMembershipDisplay();
        window._employerProfile = profile;
    } catch {
        showToast('Could not load profile from API');
    }
}

function updateMembershipDisplay() {
    const status = getMembershipStatus();
    const membershipStatusEl = document.getElementById('membershipStatusDisplay');
    if (membershipStatusEl) {
        membershipStatusEl.textContent = status === 'member' ? 'Member ✓' : 'Free';
        membershipStatusEl.className = `status-value ${status === 'member' ? 'status-member' : 'status-free'}`;
    }
}

function setupProfileEditHandlers(role) {
    document.querySelectorAll('.field-edit').forEach((btn) => {
        btn.addEventListener('click', () => openProfileEditField(btn.dataset.field, role));
    });

    document.getElementById('closeEditFieldModal')?.addEventListener('click', closeProfileEditModal);
    document.getElementById('cancelFieldBtn')?.addEventListener('click', closeProfileEditModal);

    document.getElementById('saveFieldBtn')?.addEventListener('click', async () => {
        const modal = document.getElementById('editFieldModal');
        const field = modal?.dataset.field;
        const value = document.getElementById('editFieldInput')?.value.trim();
        if (!field) return;

        try {
            if (role === 'candidate') {
                window._candidateProfile = window._candidateProfile || {};
                if (field === 'skills') {
                    window._candidateProfile.skills = value
                        .split(',')
                        .map((s) => s.trim())
                        .filter(Boolean);
                } else if (field === 'yearsOfExperience') {
                    window._candidateProfile.yearsOfExperience = parseInt(value, 10) || 0;
                } else {
                    window._candidateProfile[field] = value;
                    if (field === 'locationName') {
                        delete window._candidateProfile.latitude;
                        delete window._candidateProfile.longitude;
                    }
                }
                await profileAPI.updateCandidate(window._candidateProfile);
                localStorage.setItem('candidateProfile', JSON.stringify(window._candidateProfile));
                await loadCandidateProfileUi();
            } else {
                window._employerProfile = window._employerProfile || {};
                if (field !== 'email') {
                    window._employerProfile[field] = value;
                }
                await profileAPI.updateEmployer(window._employerProfile);
                localStorage.setItem('employerProfile', JSON.stringify(window._employerProfile));
                await loadEmployerProfileUi();
            }
            closeProfileEditModal();
            showToast('Profile updated');
        } catch (err) {
            showErrorModal('Update Failed', err.message);
        }
    });
}

function openProfileEditField(field, role) {
    const modal = document.getElementById('editFieldModal');
    const input = document.getElementById('editFieldInput');
    const title = document.getElementById('editFieldTitle');
    if (!modal || !input) return;

    title.textContent = `Edit ${field}`;
    const profile =
        role === 'candidate' ? window._candidateProfile : window._employerProfile;
    if (field === 'skills') {
        input.value = (profile?.skills || []).join(', ');
    } else {
        input.value = (profile && profile[field]) || '';
    }
    modal.dataset.field = field;
    modal.classList.add('active');
    modal.setAttribute('aria-hidden', 'false');
}

function closeProfileEditModal() {
    const modal = document.getElementById('editFieldModal');
    modal?.classList.remove('active');
    modal?.setAttribute('aria-hidden', 'true');
}

function openModal(modalId) {
    const modal = document.getElementById(modalId);
    if (!modal) return;
    modal.classList.add('active');
    document.body.style.overflow = 'hidden';
}

function closeModal(modalId) {
    const modal = document.getElementById(modalId);
    if (!modal) return;
    modal.classList.remove('active');
    if (!document.querySelector('.modal.active')) {
        document.body.style.overflow = '';
    }
}

function showSuccessModal(title, message) {
    showToast(message || title);
}

function showErrorModal(title, message) {
    alert(`${title}: ${message}`);
}

function capitalizeFirstLetter(str) {
    if (!str) return '';
    return str.charAt(0).toUpperCase() + str.slice(1);
}

function capitalizeStatus(status) {
    const statusMap = {
        pending: 'Pending',
        reviewing: 'Under Review',
        accepted: 'Accepted',
        rejected: 'Rejected',
        withdrawn: 'Withdrawn'
    };
    return statusMap[status] || capitalizeFirstLetter(status);
}

function showToast(message) {
    const toast = document.createElement('div');
    toast.style.cssText = `
        position: fixed;
        bottom: 20px;
        right: 20px;
        background-color: #10B981;
        color: white;
        padding: 1rem 1.5rem;
        border-radius: 8px;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        z-index: 10000;
        animation: slideUp 0.3s ease-out;
    `;
    toast.textContent = message;
    document.body.appendChild(toast);

    setTimeout(() => {
        toast.style.animation = 'slideDown 0.3s ease-out';
        setTimeout(() => toast.remove(), 300);
    }, 3000);
}

const style = document.createElement('style');
style.textContent = `
    @keyframes slideUp {
        from { transform: translateY(100px); opacity: 0; }
        to { transform: translateY(0); opacity: 1; }
    }
    @keyframes slideDown {
        from { transform: translateY(0); opacity: 1; }
        to { transform: translateY(100px); opacity: 0; }
    }
`;
document.head.appendChild(style);
