// API Base URL
const API_BASE = '/api';

// Current view
let currentView = 'campaigns';
let currentCampaignId = null;

// Initialize app
document.addEventListener('DOMContentLoaded', () => {
    initNavigation();
    initModal();
    initCampaignForm();
    loadCampaigns();
    loadTemplates();
    loadTemplatesForSelect();
});

// Navigation
function initNavigation() {
    const navBtns = document.querySelectorAll('.nav-btn');
    navBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            const view = btn.dataset.view;
            switchView(view);
        });
    });
}

function switchView(view) {
    // Update nav buttons
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.classList.toggle('active', btn.dataset.view === view);
    });

    // Update views
    document.querySelectorAll('.view').forEach(v => {
        v.classList.toggle('active', v.id === `${view}-view`);
    });

    currentView = view;

    // Reload data if needed
    if (view === 'campaigns') {
        loadCampaigns();
    } else if (view === 'templates') {
        loadTemplates();
    }
}

// Load campaigns
async function loadCampaigns() {
    try {
        const response = await fetch(`${API_BASE}/campaigns`);
        const campaigns = await response.json();

        const container = document.getElementById('campaigns-list');

        if (campaigns.length === 0) {
            container.innerHTML = `
                <div class="empty-state">
                    <h3>No campaigns yet</h3>
                    <p>Create your first campaign to get started</p>
                </div>
            `;
            return;
        }

        container.innerHTML = campaigns.map(campaign => `
            <div class="campaign-card" onclick="showCampaignDetails(${campaign.id})">
                <h3>${campaign.name}</h3>
                <p>
                    <span class="campaign-status status-${campaign.status}">${campaign.status}</span>
                    <span style="margin-left: 10px; color: #666;">
                        Created: ${new Date(campaign.created_at).toLocaleDateString()}
                    </span>
                </p>
            </div>
        `).join('');
    } catch (error) {
        console.error('Failed to load campaigns:', error);
    }
}

// Load templates
async function loadTemplates() {
    try {
        const response = await fetch(`${API_BASE}/templates`);
        const templates = await response.json();

        const container = document.getElementById('templates-list');

        if (templates.length === 0) {
            container.innerHTML = `
                <div class="empty-state">
                    <h3>No templates available</h3>
                    <p>Templates need to be added to the database</p>
                </div>
            `;
            return;
        }

        container.innerHTML = templates.map(template => `
            <div class="template-card">
                <h3>${template.name}</h3>
                <p><strong>Subject:</strong> ${template.subject}</p>
                <p style="color: #666; font-size: 14px;">
                    Created: ${new Date(template.created_at).toLocaleDateString()}
                </p>
            </div>
        `).join('');
    } catch (error) {
        console.error('Failed to load templates:', error);
    }
}

// Load templates for select dropdown
async function loadTemplatesForSelect() {
    try {
        const response = await fetch(`${API_BASE}/templates`);
        const templates = await response.json();

        const select = document.getElementById('campaign-template');
        select.innerHTML = '<option value="">-- Select Template --</option>' +
            templates.map(t => `<option value="${t.id}">${t.name}</option>`).join('');
    } catch (error) {
        console.error('Failed to load templates:', error);
    }
}

// Campaign form
function initCampaignForm() {
    const form = document.getElementById('campaign-form');
    form.addEventListener('submit', async (e) => {
        e.preventDefault();

        const name = document.getElementById('campaign-name').value;
        const templateId = parseInt(document.getElementById('campaign-template').value);
        const targetsText = document.getElementById('campaign-targets').value;

        // Validate inputs
        if (!name.trim()) {
            alert('Please enter a campaign name');
            return;
        }

        if (!templateId || isNaN(templateId)) {
            alert('Please select a template');
            return;
        }

        if (!targetsText.trim()) {
            alert('Please enter at least one target email');
            return;
        }

        // Create campaign
        try {
            const campaignResponse = await fetch(`${API_BASE}/campaigns`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    name: name,
                    template_id: templateId
                })
            });

            const campaign = await campaignResponse.json();

            // Add targets
            const emails = targetsText.split('\n').filter(e => e.trim());
            for (const email of emails) {
                await fetch(`${API_BASE}/targets`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        campaign_id: campaign.id,
                        email: email.trim(),
                        first_name: '',
                        last_name: '',
                        position: ''
                    })
                });
            }

            // Автоматически запускаем кампанию
            await fetch(`${API_BASE}/campaigns/${campaign.id}/launch`, {
                method: 'POST'
            });

            alert('Campaign created and launched successfully!');
            form.reset();
            switchView('campaigns');
        } catch (error) {
            console.error('Failed to create campaign:', error);
            alert('Failed to create campaign');
        }
    });
}

// Show campaign details
async function showCampaignDetails(campaignId) {
    currentCampaignId = campaignId;

    try {
        // Load campaign
        const campaignResponse = await fetch(`${API_BASE}/campaigns/${campaignId}`);
        const campaign = await campaignResponse.json();

        // Load stats
        const statsResponse = await fetch(`${API_BASE}/campaigns/${campaignId}/stats`);
        const stats = await statsResponse.json();

        // Load results
        const resultsResponse = await fetch(`${API_BASE}/campaigns/${campaignId}/results`);
        const results = await resultsResponse.json();

        // Update modal
        document.getElementById('modal-campaign-name').textContent = campaign.name;

        document.getElementById('modal-campaign-stats').innerHTML = `
            <div class="stats-grid">
                <div class="stat-card">
                    <h4>Total</h4>
                    <div class="number">${stats.total}</div>
                </div>
                <div class="stat-card">
                    <h4>Sent</h4>
                    <div class="number">${stats.sent}</div>
                </div>
                <div class="stat-card">
                    <h4>Opened</h4>
                    <div class="number">${stats.opened}</div>
                </div>
                <div class="stat-card">
                    <h4>Clicked</h4>
                    <div class="number">${stats.clicked}</div>
                </div>
                <div class="stat-card">
                    <h4>Submitted</h4>
                    <div class="number">${stats.submitted}</div>
                </div>
            </div>
        `;

        document.getElementById('modal-campaign-results').innerHTML = `
            <h3>Results</h3>
            <table class="results-table">
                <thead>
                    <tr>
                        <th>Email</th>
                        <th>Sent</th>
                        <th>Opened</th>
                        <th>Clicked</th>
                        <th>Submitted</th>
                        <th>Data</th>
                    </tr>
                </thead>
                <tbody>
                    ${results.map(r => `
                        <tr>
                            <td>${r.email}</td>
                            <td>${r.sent ? '<span class="badge badge-success">Yes</span>' : '<span class="badge badge-danger">No</span>'}</td>
                            <td>${r.opened ? '<span class="badge badge-success">Yes</span>' : '<span class="badge badge-danger">No</span>'}</td>
                            <td>${r.clicked ? '<span class="badge badge-success">Yes</span>' : '<span class="badge badge-danger">No</span>'}</td>
                            <td>${r.submitted ? '<span class="badge badge-success">Yes</span>' : '<span class="badge badge-danger">No</span>'}</td>
                            <td style="font-size: 12px; max-width: 300px; word-break: break-all;">${r.data || '-'}</td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        `;

        // Show/hide launch button
        const launchBtn = document.getElementById('launch-campaign-btn');
        if (campaign.status === 'draft') {
            launchBtn.style.display = 'block';
        } else {
            launchBtn.style.display = 'none';
        }

        // Show modal
        document.getElementById('campaign-modal').classList.add('active');
    } catch (error) {
        console.error('Failed to load campaign details:', error);
    }
}

// Modal
function initModal() {
    const modal = document.getElementById('campaign-modal');
    const closeBtn = modal.querySelector('.close');

    closeBtn.addEventListener('click', () => {
        modal.classList.remove('active');
    });

    window.addEventListener('click', (e) => {
        if (e.target === modal) {
            modal.classList.remove('active');
        }
    });

    // Launch campaign button
    document.getElementById('launch-campaign-btn').addEventListener('click', async () => {
        if (!confirm('Are you sure you want to launch this campaign?')) {
            return;
        }

        try {
            await fetch(`${API_BASE}/campaigns/${currentCampaignId}/launch`, {
                method: 'POST'
            });

            alert('Campaign launched successfully!');
            modal.classList.remove('active');
            loadCampaigns();
        } catch (error) {
            console.error('Failed to launch campaign:', error);
            alert('Failed to launch campaign');
        }
    });
}
