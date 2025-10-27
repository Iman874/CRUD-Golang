const API_URL = 'http://localhost:8080/api';
let isEditing = false;

// Load users when page loads
document.addEventListener('DOMContentLoaded', loadUsers);

// Form submit handler
document.getElementById('userForm').addEventListener('submit', handleSubmit);

// Load all users
async function loadUsers() {
    try {
        const response = await fetch(`${API_URL}/users`);
        const users = await response.json();
        displayUsers(users);
    } catch (error) {
        console.error('Error loading users:', error);
        alert('Failed to load users');
    }
}

// Display users in table
function displayUsers(users) {
    const tableBody = document.getElementById('userTableBody');
    tableBody.innerHTML = '';

    users.forEach(user => {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${user.ID}</td>
            <td>${user.name}</td>
            <td>${user.email}</td>
            <td>
                <button class="btn btn-sm btn-primary btn-action" onclick="editUser(${user.ID})">Edit</button>
                <button class="btn btn-sm btn-danger btn-action" onclick="deleteUser(${user.ID})">Delete</button>
            </td>
        `;
        tableBody.appendChild(row);
    });
}

// Handle form submission
async function handleSubmit(e) {
    e.preventDefault();

    const userData = {
        name: document.getElementById('name').value,
        email: document.getElementById('email').value,
        password: document.getElementById('password').value
    };

    const userId = document.getElementById('userId').value;

    try {
        let url = `${API_URL}/users`;
        let method = 'POST';

        if (isEditing) {
            url += `/${userId}`;
            method = 'PUT';
        }

        const response = await fetch(url, {
            method: method,
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(userData)
        });

        if (!response.ok) {
            throw new Error('Network response was not ok');
        }

        loadUsers();
        resetForm();
        alert(isEditing ? 'User updated successfully!' : 'User created successfully!');
    } catch (error) {
        console.error('Error:', error);
        alert('Failed to save user');
    }
}

// Edit user
async function editUser(id) {
    try {
        const response = await fetch(`${API_URL}/users/${id}`);
        const user = await response.json();

        document.getElementById('userId').value = user.ID;
        document.getElementById('name').value = user.name;
        document.getElementById('email').value = user.email;
        document.getElementById('password').value = ''; // Don't show password

        document.getElementById('formTitle').textContent = 'Edit User';
        isEditing = true;
    } catch (error) {
        console.error('Error loading user:', error);
        alert('Failed to load user details');
    }
}

// Delete user
async function deleteUser(id) {
    if (!confirm('Are you sure you want to delete this user?')) {
        return;
    }

    try {
        const response = await fetch(`${API_URL}/users/${id}`, {
            method: 'DELETE'
        });

        if (!response.ok) {
            throw new Error('Network response was not ok');
        }

        loadUsers();
        alert('User deleted successfully!');
    } catch (error) {
        console.error('Error:', error);
        alert('Failed to delete user');
    }
}

// Reset form
function resetForm() {
    document.getElementById('userForm').reset();
    document.getElementById('userId').value = '';
    document.getElementById('formTitle').textContent = 'Add New User';
    isEditing = false;
}