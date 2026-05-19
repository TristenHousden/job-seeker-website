const API_BASE_URL = 'http://localhost:8000/api';

function getAuthToken() {
    return localStorage.getItem('authToken');
}

async function apiCall(endpoint, options = {}) {
    const url = `${API_BASE_URL}${endpoint}`;
    const headers = {
        'Content-Type': 'application/json',
        ...options.headers
    };

    const token = getAuthToken();
    if (token && !options.skipAuth) {
        headers['Authorization'] = `Bearer ${token}`;
    }

    const response = await fetch(url, {
        ...options,
        headers
    });

    if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.message || `HTTP Error: ${response.status}`);
    }

    if (response.status === 204) {
        return null;
    }

    return await response.json();
}

const authAPI = {
    signup: async (email, password, role) => {
        return apiCall('/auth/signup', {
            method: 'POST',
            body: JSON.stringify({ email, password, role }),
            skipAuth: true
        });
    },
    login: async (email, password) => {
        return apiCall('/auth/login', {
            method: 'POST',
            body: JSON.stringify({ email, password }),
            skipAuth: true
        });
    },
    logout: async () => {
        return apiCall('/auth/logout', { method: 'POST' });
    }
};

const jobsAPI = {
    search: async (params = {}) => {
        const queryString = new URLSearchParams(params).toString();
        return apiCall(`/jobs${queryString ? '?' + queryString : ''}`);
    },
    getRecommendations: async () => {
        return apiCall('/jobs/recommendations');
    },
    getById: async (jobId) => {
        return apiCall(`/jobs/${jobId}`);
    },
    create: async (jobData) => {
        return apiCall('/jobs', {
            method: 'POST',
            body: JSON.stringify(jobData)
        });
    },
    update: async (jobId, jobData) => {
        return apiCall(`/jobs/${jobId}`, {
            method: 'PUT',
            body: JSON.stringify(jobData)
        });
    },
    delete: async (jobId) => {
        return apiCall(`/jobs/${jobId}`, { method: 'DELETE' });
    }
};

const applicationsAPI = {
    apply: async (jobId) => {
        return apiCall(`/jobs/${jobId}/applications`, { method: 'POST' });
    },
    getForJob: async (jobId) => {
        return apiCall(`/jobs/${jobId}/applications`);
    },
    getForCandidate: async () => {
        return apiCall('/applications/candidate');
    },
    updateStatus: async (applicationId, status) => {
        return apiCall(`/applications/${applicationId}`, {
            method: 'PUT',
            body: JSON.stringify({ status })
        });
    }
};

const profileAPI = {
    getCandidate: async () => {
        return apiCall('/profile/candidate');
    },
    createCandidate: async (profileData) => {
        return apiCall('/profile/candidate', {
            method: 'POST',
            body: JSON.stringify(profileData)
        });
    },
    updateCandidate: async (profileData) => {
        return apiCall('/profile/candidate', {
            method: 'PUT',
            body: JSON.stringify(profileData)
        });
    },
    getEmployer: async () => {
        return apiCall('/profile/employer');
    },
    createEmployer: async (profileData) => {
        return apiCall('/profile/employer', {
            method: 'POST',
            body: JSON.stringify(profileData)
        });
    },
    updateEmployer: async (profileData) => {
        return apiCall('/profile/employer', {
            method: 'PUT',
            body: JSON.stringify(profileData)
        });
    }
};

function getMembershipStatus() {
    return localStorage.getItem('membership') || 'free';
}

function setMembershipStatus(status) {
    localStorage.setItem('membership', status);
    if (status === 'member') {
        const now = new Date();
        const expiry = new Date(now.getFullYear(), now.getMonth() + 1, now.getDate(), now.getHours(), now.getMinutes(), now.getSeconds());
        localStorage.setItem('membershipExpiry', expiry.toISOString());
    } else {
        localStorage.removeItem('membershipExpiry');
    }
}

let currentUser = null;
let userType = null;
let currentJobId = null;
let currentConversation = null;
let savedJobs = [];

document.addEventListener('DOMContentLoaded', function() {
    initializeApp();
    setupEventListeners();
});

function initializeApp() {
    loadFromLocalStorage();
    navigateTo('landing');

    const pageParams = new URLSearchParams(window.location.search);
    if (pageParams.get('open') === 'signin') {
        setTimeout(() => openSignInModal(), 0);
    }
}

function setupEventListeners() {
    document.querySelector('.hamburger')?.addEventListener('click', toggleMobileMenu);

    const registerTypeTrigger = document.getElementById('openRegisterTypeModal');
    registerTypeTrigger?.addEventListener('click', function(e) {
        e.preventDefault();
        openModal('registerTypeModal');
    });

    const signInRegisterTrigger = document.getElementById('openRegisterTypeFromSignIn');
    signInRegisterTrigger?.addEventListener('click', function(e) {
        e.preventDefault();
        closeSignInModal();
        openModal('registerTypeModal');
    });

    const signInFromRegisterTrigger = document.getElementById('openSignInFromRegister');
    signInFromRegisterTrigger?.addEventListener('click', function(e) {
        e.preventDefault();
        closeModal('registerTypeModal');
        openSignInModal();
    });

    document.querySelectorAll('[data-close-modal]').forEach(btn => {
        btn.addEventListener('click', function() {
            const modalId = this.getAttribute('data-close-modal');
            if (modalId) {
                closeModal(modalId);
            }
        });
    });

    document.addEventListener('keydown', function(e) {
        if (e.key === 'Escape') {
            document.querySelectorAll('.modal.active').forEach(modal => {
                modal.classList.remove('active');
            });
            document.body.style.overflow = '';
        }
    });

    document.addEventListener('click', function(e) {
        if (!e.target.closest('.notification-btn') && !e.target.closest('#notificationDropdown')) {
            document.getElementById('notificationDropdown')?.classList.remove('active');
        }
        if (!e.target.closest('.profile-btn') && !e.target.closest('#profileMenu')) {
            document.getElementById('profileMenu')?.classList.remove('active');
        }

        const signinModal = document.getElementById('signinModal');
        if (e.target === signinModal) {
            closeSignInModal();
        }

        const registerTypeModal = document.getElementById('registerTypeModal');
        if (e.target === registerTypeModal) {
            closeModal('registerTypeModal');
        }
    });
}

function navigateTo(page) {
    document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));

    const pageElement = document.getElementById(page + 'Page');
    if (pageElement) {
        pageElement.classList.add('active');
        window.scrollTo(0, 0);
    }

    switch (page) {
        case 'candidate-dashboard':
            initializeCandidateDashboard();
            break;
        case 'employer-dashboard':
            initializeEmployerDashboard();
            break;
        case 'job-detail':
            initializeJobDetail();
            break;
    }
}

function switchCandidateSection(section) {
    document.querySelectorAll('#candidateDashboardPage .content-section').forEach(s => {
        s.classList.remove('active');
    });
    document.getElementById(section + 'Section').classList.add('active');

    document.querySelectorAll('.candidate-sidebar .nav-item').forEach(item => {
        item.classList.remove('active');
    });
    event.target.closest('.nav-item').classList.add('active');

    if (section === 'jobs') {
        renderJobsGrid();
    } else if (section === 'applications') {
        renderApplications();
    } else if (section === 'saved') {
        renderSavedJobs();
    } else if (section === 'messages') {
        renderConversations('candidate');
    }
}

function switchEmployerSection(section) {
    document.querySelectorAll('#employerDashboardPage .content-section').forEach(s => {
        s.classList.remove('active');
    });
    document.getElementById(section.replace('-', '') + 'Section').classList.add('active');

    document.querySelectorAll('.employer-sidebar .nav-item').forEach(item => {
        item.classList.remove('active');
    });
    event.target.closest('.nav-item').classList.add('active');

    if (section === 'candidates') {
        renderCandidatesGrid();
    } else if (section === 'messages') {
        renderConversations('employer');
    }
}

function handleHeroFindWork() {
    if (currentUser && userType === 'candidate') {
        navigateTo('candidate-dashboard');
    } else {
        openSignInModal();
    }
}

function handleHeroPostJob() {
    if (currentUser && userType === 'employer') {
        navigateTo('employer-dashboard');
    } else {
        openSignInModal();
    }
}

function checkAndNavigate(userRole, destination) {
    if (currentUser && userType === userRole) {
        window.location.href = destination;
    } else {
        localStorage.setItem('redirectAfterSignIn', destination);
        openSignInModal();
    }
}

function openSignInModal() {
    document.getElementById('signinModal').classList.add('active');
    document.body.style.overflow = 'hidden';
}

function closeSignInModal() {
    document.getElementById('signinModal').classList.remove('active');
    document.body.style.overflow = 'auto';
    document.getElementById('signin-email').value = '';
    document.getElementById('signin-password').value = '';
}

function handleSignIn(e) {
    e.preventDefault();
    const email = document.getElementById('signin-email').value;
    const password = document.getElementById('signin-password').value;

    authAPI.login(email, password)
        .then(response => {
            localStorage.setItem('authToken', response.accessToken);
            localStorage.setItem('refreshToken', response.refreshToken);

            return profileAPI.getCandidate()
                .then(() => {
                    currentUser = { email, name: email };
                    userType = 'candidate';
                })
                .catch(() => {
                    return profileAPI.getEmployer()
                        .then(() => {
                            currentUser = { email, name: email };
                            userType = 'employer';
                        });
                });
        })
        .then(() => {
            const redirectDest = localStorage.getItem('redirectAfterSignIn');

            saveToLocalStorage();
            closeSignInModal();
            showSuccessModal('Welcome back!', 'You have been signed in successfully.');

            const destination = redirectDest || 'candidate-dashboard';
            localStorage.removeItem('redirectAfterSignIn');

            setTimeout(() => {
                if (destination && destination.endsWith('.html')) {
                    window.location.href = destination;
                } else {
                    navigateTo(destination);
                }
            }, 1500);
        })
        .catch(error => {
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
    const education = document.getElementById('candidate-education').value;
    const major = document.getElementById('candidate-field').value;
    const yearsOfExperience = parseInt(document.getElementById('candidate-experience').value) || 0;
    const skills = document.getElementById('candidate-skills').value.split(',').map(s => s.trim()).filter(s => s);
    const locationName = document.getElementById('candidate-location').value;
    const latitude = parseFloat(document.getElementById('candidate-latitude').value);
    const longitude = parseFloat(document.getElementById('candidate-longitude').value);

    if (password !== confirmPassword) {
        showErrorModal('Registration Failed', 'Passwords do not match. Please type the same password twice.');
        return;
    }

    authAPI.signup(email, password, 'candidate')
        .then(() => {
            return authAPI.login(email, password)
                .then(loginResponse => {
                    localStorage.setItem('authToken', loginResponse.accessToken);
                    localStorage.setItem('refreshToken', loginResponse.refreshToken);
                    currentUser = { name: fullName, email: email };
                    userType = 'candidate';
                    saveToLocalStorage();

                    return profileAPI.createCandidate({
                        fullName,
                        phone,
                        education,
                        major,
                        yearsOfExperience,
                        skills,
                        locationName,
                        latitude,
                        longitude
                    });
                });
        })
        .then(() => {
            showSuccessModal('Account Created!', 'Welcome to Intelligent Talent Matching Platform. Your account has been created successfully.');
            setTimeout(() => navigateTo('candidate-dashboard'), 1500);
        })
        .catch(error => {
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

    authAPI.signup(email, password, 'employer')
        .then(() => {
            return authAPI.login(email, password)
                .then(loginResponse => {
                    localStorage.setItem('authToken', loginResponse.accessToken);
                    localStorage.setItem('refreshToken', loginResponse.refreshToken);
                    currentUser = { name: companyName, email: email };
                    userType = 'employer';
                    saveToLocalStorage();

                    return profileAPI.createEmployer({
                        companyName,
                        description,
                        website
                    });
                });
        })
        .then(() => {
            showSuccessModal('Account Created!', 'Welcome to Intelligent Talent Matching Platform. Your company account has been created.');
            setTimeout(() => navigateTo('employer-dashboard'), 1500);
        })
        .catch(error => {
            showErrorModal('Registration Failed', error.message || 'Unable to create account');
        });
}

function handleGoogleSignIn() {
    showSuccessModal('Google Sign In', 'Simulated Google authentication. Redirecting to dashboard...');
    currentUser = {
        name: 'John Doe',
        email: 'john@example.com',
        type: 'candidate'
    };
    userType = 'candidate';
    saveToLocalStorage();
    setTimeout(() => navigateTo('candidate-dashboard'), 1500);
}

function initializeCandidateDashboard() {
    renderJobsGrid();
    renderApplications();
    renderSavedJobs();
    renderConversations('candidate');
}

function renderJobsGrid() {
    const grid = document.getElementById('jobsGrid');
    if (!grid) return;
    grid.innerHTML = '<p>Loading jobs...</p>';
    const filters = window.jobFilters || null;
    const fetcher = filters ? jobsAPI.search(filters) : jobsAPI.getRecommendations();

    fetcher
        .then(jobs => {
            if (!jobs || jobs.length === 0) {
                grid.innerHTML = '<p style="text-align:center; color:var(--gray-600)">No jobs available.</p>';
                return;
            }

            const membership = getMembershipStatus();
            const visibleJobs = membership === 'member' ? jobs : jobs.slice(0, 10);

            grid.innerHTML = visibleJobs.map(job => `
                <div class="job-card">
                    <div class="job-card-header">
                        <h3>${job.title || 'Untitled'}</h3>
                        <button class="save-btn" onclick="toggleSaveJob('${job.id}')" title="Save job">💾</button>
                    </div>
                    <p class="job-company">${job.companyName || job.companyId || 'Company'} • ${job.locationName || job.workMode || ''}</p>
                    <p class="job-salary">${job.salary || ''}</p>
                    <div class="job-tags">
                        ${(job.requiredSkills || []).slice(0, 3).map(s => `<span class="tag">${s}</span>`).join('')}
                    </div>
                    <button class="btn-primary-small" onclick="viewJobDetail('${job.id}')">View Job</button>
                </div>
            `).join('');
        })
        .catch(err => {
            console.error('Failed to load jobs:', err);
            grid.innerHTML = '<p style="text-align:center; color:var(--gray-600)">Unable to load jobs.</p>';
        });
}

function renderApplications() {
    const container = document.getElementById('applicationsContainer');
    if (!container) return;
    container.innerHTML = '<p>Loading applications...</p>';
    applicationsAPI.getForCandidate()
        .then(list => {
            if (!list || list.length === 0) {
                container.innerHTML = '<p style="text-align:center; color:var(--gray-600)">No applications found.</p>';
                return;
            }

            container.innerHTML = list.map(app => `
                <div class="application-item">
                    <div class="app-header">
                        <h4>${app.job?.title || app.jobTitle || 'Job'}</h4>
                        <span class="app-status status-${app.status}">${capitalizeStatus(app.status)}</span>
                    </div>
                    <p class="app-company">${app.job?.companyName || app.company || ''}</p>
                    <p class="app-date">Applied ${new Date(app.createdAt || app.date || Date.now()).toLocaleDateString()}</p>
                </div>
            `).join('');
        })
        .catch(err => {
            console.error('Error loading applications:', err);
            container.innerHTML = '<p style="text-align:center; color:var(--gray-600)">Unable to load applications.</p>';
        });
}

function renderSavedJobs() {
    const grid = document.getElementById('savedJobsGrid');
    if (!grid) return;
    if (savedJobs.length === 0) {
        grid.innerHTML = '<p style="grid-column: 1/-1; text-align: center; padding: 2rem; color: var(--gray-500);">No saved jobs yet.</p>';
        return;
    }

    Promise.all(savedJobs.map(id => jobsAPI.getById(id).catch(() => null)))
        .then(results => {
            const jobs = results.filter(Boolean);
            if (jobs.length === 0) {
                grid.innerHTML = '<p style="text-align:center; color:var(--gray-600)">No saved jobs available.</p>';
                return;
            }

            grid.innerHTML = jobs.map(job => `
                <div class="job-card">
                    <div class="job-card-header">
                        <h3>${job.title || 'Untitled'}</h3>
                        <button class="save-btn" onclick="toggleSaveJob('${job.id}')" title="Remove from saved">💾</button>
                    </div>
                    <p class="job-company">${job.companyName || job.companyId || ''} • ${job.locationName || ''}</p>
                    <div class="job-tags">${(job.requiredSkills || []).slice(0, 3).map(s => `<span class="tag">${s}</span>`).join('')}</div>
                    <button class="btn-primary-small" onclick="viewJobDetail('${job.id}')">View Job</button>
                </div>
            `).join('');
        })
        .catch(err => {
            console.error('Error loading saved jobs:', err);
            grid.innerHTML = '<p style="text-align:center; color:var(--gray-600)">Unable to load saved jobs.</p>';
        });
}

function toggleSaveJob(jobId) {
    if (savedJobs.includes(jobId)) {
        savedJobs = savedJobs.filter(id => id !== jobId);
    } else {
        savedJobs.push(jobId);
    }
    saveToLocalStorage();
    renderJobsGrid();
    renderSavedJobs();
    showToast('Job saved successfully!');
}

function filterJobs() {
    renderJobsGrid();
}

function viewJobDetail(jobId) {
    currentJobId = jobId;
    navigateTo('job-detail');
}

function initializeJobDetail() {
    if (!currentJobId) return;
    const header = document.getElementById('jobDetailHeader');
    header.innerHTML = '<p>Loading job...</p>';

    jobsAPI.getById(currentJobId)
        .then(job => {
            if (!job) {
                header.innerHTML = '<p>Job not found.</p>';
                return;
            }

            header.innerHTML = `<h1>${job.title || 'Untitled'}</h1><p>${job.companyName || job.companyId || ''} • ${job.locationName || ''}</p>`;

            document.getElementById('jobDescription').textContent = job.description || '';
            const req = document.getElementById('jobRequirements');
            if (job.requirements) {
                req.innerHTML = `<ul>${job.requirements.split('.').filter(r => r.trim()).map(r => `<li>${r.trim()}.</li>`).join('')}</ul>`;
            } else {
                req.innerHTML = '';
            }

            document.getElementById('jobType').textContent = capitalizeFirstLetter(job.workMode || '');
            document.getElementById('jobLocation').textContent = job.locationName || '';
            document.getElementById('jobSalary').textContent = job.salary || '';
            document.getElementById('jobPosted').textContent = job.createdAt ? new Date(job.createdAt).toLocaleDateString() : '';

            document.getElementById('companyName').textContent = job.companyName || job.companyId || '';
            document.getElementById('companyLogo').textContent = (job.companyName || '').charAt(0) || '';

            document.getElementById('jobSkills').innerHTML = (job.requiredSkills || []).map(skill => `<span class="tag">${skill}</span>`).join('');
        })
        .catch(err => {
            console.error('Failed to load job detail:', err);
            header.innerHTML = '<p>Unable to load job details.</p>';
        });
}

function applyForJob() {
    openModal('applicationModal');
}

function handleJobApplication(e) {
    e.preventDefault();
    closeModal('applicationModal');
    showSuccessModal('Application Submitted!', 'Your application has been sent successfully. The employer will review it shortly.');
    setTimeout(() => {
        navigateTo('candidate-dashboard');
        switchCandidateSection('applications');
    }, 1500);
}

function saveJob(btn) {
    if (currentJobId) {
        toggleSaveJob(currentJobId);
    }
}

function initializeEmployerDashboard() {
    renderCandidatesGrid();
    renderConversations('employer');
}

function renderCandidatesGrid() {
    const grid = document.getElementById('candidatesGrid') || document.getElementById('employerCandidateList');
    const cards = Array.from(document.querySelectorAll('.employer-candidate-card'));
    const filters = window.candidateFilters || null;

    if (cards.length > 0) {
        cards.forEach(card => {
            let visible = true;
            if (filters) {
                if (filters.location && !(card.dataset.location || '').toLowerCase().includes(filters.location)) visible = false;
                if (filters.skills && filters.skills.length > 0) {
                    const cardSkills = (card.dataset.skills || '').toLowerCase();
                    if (!filters.skills.every(s => cardSkills.includes(s))) visible = false;
                }
            }
            card.style.display = visible ? '' : 'none';
        });

        const countElem = document.getElementById('searchResultsCountEmp');
        if (countElem) {
            const visibleCount = cards.filter(c => c.style.display !== 'none').length;
            countElem.textContent = `${visibleCount} candidate${visibleCount === 1 ? '' : 's'} shown`;
        }

        return;
    }

    if (!grid) return;
    grid.innerHTML = '<p style="text-align:center; color:var(--gray-600)">Candidate list will load from the API when available.</p>';
}

function filterCandidates() {
    renderCandidatesGrid();
}

function viewCandidateProfile(candidateId) {
    showToast('Loading candidate profile...');
}

function messageCandidates(candidateId) {
    startConversation('Candidate');
}

function handlePostJob(e) {
    e.preventDefault();
    showSuccessModal('Job Posted!', 'Your job listing has been published and is now visible to candidates.');
    setTimeout(() => {
        navigateTo('employer-dashboard');
        switchEmployerSection('jobs');
    }, 1500);
}

function renderConversations(userType) {
    const container = userType === 'candidate' ?
        document.getElementById('conversationsList') :
        document.getElementById('employerConversationsList');

    if (!container) return;
    container.innerHTML = '<p style="text-align:center; color:var(--gray-600)">No conversations to display.</p>';
}

function selectConversation(userType, convId, convName) {
    currentConversation = convId;

    const chatTitle = userType === 'candidate' ?
        document.getElementById('chatTitle') :
        document.getElementById('employerChatTitle');
    const chatMessages = userType === 'candidate' ?
        document.getElementById('chatMessages') :
        document.getElementById('employerChatMessages');
    const chatInput = userType === 'candidate' ?
        document.getElementById('chatInputArea') :
        document.getElementById('employerChatInputArea');

    chatTitle.textContent = convName;
    chatInput.style.display = 'flex';
    chatMessages.innerHTML = '<p style="text-align:center; color:var(--gray-600)">Messages will load from the API.</p>';

    document.querySelectorAll('.conversation-item').forEach(item => {
        item.classList.remove('active');
    });
}

function sendMessage() {
    const input = document.getElementById('messageInput');
    const text = input.value.trim();
    if (!text) return;

    const chatMessages = document.getElementById('chatMessages');
    const message = document.createElement('div');
    message.className = 'message sent';
    message.innerHTML = `<div class="message-content">${text}</div>`;
    chatMessages.appendChild(message);

    input.value = '';
    chatMessages.scrollTop = chatMessages.scrollHeight;
}

function sendEmployerMessage() {
    const input = document.getElementById('employerMessageInput');
    const text = input.value.trim();
    if (!text) return;

    const chatMessages = document.getElementById('employerChatMessages');
    const message = document.createElement('div');
    message.className = 'message sent';
    message.innerHTML = `<div class="message-content">${text}</div>`;
    chatMessages.appendChild(message);

    input.value = '';
    chatMessages.scrollTop = chatMessages.scrollHeight;
}

function startConversation(name) {
    currentConversation = 1;
    switchEmployerSection('messages');
    setTimeout(() => selectConversation('employer', currentConversation, name), 100);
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
    const modal = document.getElementById('successModal');
    document.getElementById('successTitle').textContent = title;
    document.getElementById('successMessage').textContent = message;
    modal.classList.add('active');
}

function showErrorModal(title, message) {
    alert(`${title}: ${message}`);
}

function toggleNotifications() {
    document.getElementById('notificationDropdown').classList.toggle('active');
}

function toggleProfileMenu() {
    document.getElementById('profileMenu').classList.toggle('active');
}

function toggleMobileMenu() {
    document.querySelector('.nav-menu').classList.toggle('active');
}

function capitalizeFirstLetter(str) {
    return str.charAt(0).toUpperCase() + str.slice(1);
}

function capitalizeStatus(status) {
    const statusMap = {
        pending: 'Pending',
        reviewing: 'Under Review',
        accepted: 'Interview',
        rejected: 'Rejected'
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

function scrollToSection(sectionId) {
    const element = document.getElementById(sectionId);
    if (element) {
        element.scrollIntoView({ behavior: 'smooth' });
    }
}

function saveToLocalStorage() {
    localStorage.setItem('currentUser', JSON.stringify(currentUser));
    localStorage.setItem('userType', userType);
    localStorage.setItem('savedJobs', JSON.stringify(savedJobs));
}

function loadFromLocalStorage() {
    const user = localStorage.getItem('currentUser');
    const type = localStorage.getItem('userType');
    const saved = localStorage.getItem('savedJobs');

    if (user) currentUser = JSON.parse(user);
    if (type) userType = type;
    if (saved) savedJobs = JSON.parse(saved);
}

const style = document.createElement('style');
style.textContent = `
    @keyframes slideUp {
        from {
            transform: translateY(100px);
            opacity: 0;
        }
        to {
            transform: translateY(0);
            opacity: 1;
        }
    }

    @keyframes slideDown {
        from {
            transform: translateY(0);
            opacity: 1;
        }
        to {
            transform: translateY(100px);
            opacity: 0;
        }
    }
`;
document.head.appendChild(style);
