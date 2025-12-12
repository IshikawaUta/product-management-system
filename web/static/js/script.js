document.addEventListener('DOMContentLoaded', () => {
    const loginArea = document.getElementById('login-area');
    const dashboardArea = document.getElementById('dashboard-area');
    const loginForm = document.getElementById('login-form');
    const logoutBtn = document.getElementById('logout-btn');
    const productListBody = document.getElementById('product-list-body');
    const productForm = document.getElementById('product-form');
    const productModal = new bootstrap.Modal(document.getElementById('productModal')); // Inisialisasi Modal Bootstrap
    const modalTitle = document.getElementById('productModalLabel');
    const productIdField = document.getElementById('product-id');
    const modalSubmitBtn = document.getElementById('modal-submit-btn');
    const loginAlert = document.getElementById('login-alert');
    const messageAlert = document.getElementById('message-alert');

    // Menggunakan window.location.origin untuk baseURL
    const API_BASE_URL = window.location.origin;

    let isEdit = false;
    let currentToken = localStorage.getItem('jwtToken');

    // --- UTILITIES & AUTH CHECK ---

    function checkAuth() {
        if (currentToken) {
            loginArea.classList.add('d-none');
            dashboardArea.classList.remove('d-none');
            fetchProducts();
        } else {
            loginArea.classList.remove('d-none');
            dashboardArea.classList.add('d-none');
            // Bersihkan token yang mungkin kadaluarsa
            localStorage.removeItem('jwtToken'); 
            productListBody.innerHTML = ''; 
        }
    }

    function showAlert(type, message) {
        messageAlert.textContent = message;
        messageAlert.className = `alert alert-${type}`;
        messageAlert.classList.remove('d-none');
        setTimeout(() => {
            messageAlert.classList.add('d-none');
        }, 5000);
    }

    // --- AUTENTIKASI ---

    loginForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const username = e.target.username.value;
        const password = e.target.password.value;

        loginAlert.classList.add('d-none');

        try {
            const response = await fetch(`${API_BASE_URL}/api/admin/login`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, password })
            });

            const data = await response.json();

            if (response.ok) {
                currentToken = data.token;
                localStorage.setItem('jwtToken', currentToken);
                checkAuth();
                showAlert('success', 'Login berhasil!');
            } else {
                loginAlert.textContent = data.error || 'Username atau password salah.';
                loginAlert.classList.remove('d-none');
            }
        } catch (error) {
            console.error(error);
            loginAlert.textContent = 'Terjadi kesalahan koneksi server.';
            loginAlert.classList.remove('d-none');
        }
    });

    logoutBtn.addEventListener('click', () => {
        currentToken = null;
        checkAuth();
        showAlert('warning', 'Anda telah logout.');
    });

    // --- CRUD Produk: READ ---

    async function fetchProducts() {
        if (!currentToken) return;

        try {
            const response = await fetch(`${API_BASE_URL}/api/products`, {
                method: 'GET',
                headers: { 'Authorization': `Bearer ${currentToken}` }
            });

            if (response.status === 401) {
                showAlert('danger', 'Sesi kadaluarsa. Silakan login kembali.');
                logoutBtn.click();
                return;
            }
            if (!response.ok) {
                throw new Error('Gagal mengambil data produk dari API.');
            }

            const products = await response.json();
            renderProducts(products);

        } catch (error) {
            console.error('Error fetching products:', error);
            showAlert('danger', error.message || 'Gagal memuat daftar produk.');
            renderProducts(null); // Panggil render dengan null jika terjadi error network/server
        }
    }

    function renderProducts(products) {
        productListBody.innerHTML = '';
        
        // Perbaikan: Mencegah 'Cannot read properties of null (reading 'length')'
        if (!Array.isArray(products) || products.length === 0) {
            productListBody.innerHTML = '<tr><td colspan="6" class="text-center" style="color: #ffffff;">//NO-DATA-FOUND//</td></tr>';
            return;
        }

        products.forEach(product => {
            const row = productListBody.insertRow();
            // Mengganti format harga ke "CREDITS" untuk tema cyberpunk
            row.innerHTML = `
                <td style="color: #ffffff;">${product.id.substring(0, 8)}...</td>
                <td style="color: #ffffff;">${product.name}</td>
                <td style="color: #ffffff;">${product.description.substring(0, 30)}${product.description.length > 30 ? '...' : ''}</td>
                <td style="color: #ffffff;">${product.price.toLocaleString('id-ID')} CREDITS</td>
                <td style="color: #ffffff;">${product.stock}</td>
                <td>
                    <button class="btn btn-sm btn-info edit-btn" data-id="${product.id}">EDIT</button>
                    <button class="btn btn-sm btn-danger delete-btn" data-id="${product.id}">DELETE</button>
                </td>
            `;
        });
        
        document.querySelectorAll('.edit-btn').forEach(btn => btn.addEventListener('click', loadProductForEdit));
        document.querySelectorAll('.delete-btn').forEach(btn => btn.addEventListener('click', deleteProduct));
    }

    // --- CRUD Produk: CREATE & UPDATE ---

    // Modal Setup: Reset form saat modal dibuka untuk tambah baru
    document.getElementById('add-product-btn').addEventListener('click', () => {
        isEdit = false;
        modalTitle.textContent = 'ADD_NEW_PRODUCT';
        modalSubmitBtn.textContent = 'UPLOAD_DATA';
        productForm.reset();
        productIdField.value = '';
    });

    // Load Product for Edit
    async function loadProductForEdit(e) {
        const id = e.target.dataset.id;
        isEdit = true;
        modalTitle.textContent = 'EDIT_PRODUCT_HASH';
        modalSubmitBtn.textContent = 'COMMIT_CHANGES';
        productModal.show(); // Tampilkan modal

        try {
            const response = await fetch(`${API_BASE_URL}/api/products/${id}`, {
                headers: { 'Authorization': `Bearer ${currentToken}` }
            });
            
            if (response.status === 404) throw new Error('Product_Hash tidak ditemukan.');
            if (!response.ok) throw new Error('Akses ditolak atau kesalahan data.');
            
            const product = await response.json();
            
            productIdField.value = product.id;
            document.getElementById('product-name').value = product.name;
            document.getElementById('product-desc').value = product.description;
            document.getElementById('product-price').value = product.price;
            document.getElementById('product-stock').value = product.stock;

        } catch (error) {
            productModal.hide();
            showAlert('danger', error.message);
        }
    }

    // Submit Form (Create/Update)
    productForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const id = productIdField.value;
        const method = isEdit ? 'PUT' : 'POST';
        const url = isEdit ? `${API_BASE_URL}/api/products/${id}` : `${API_BASE_URL}/api/products`;
        
        // Validasi minimal
        if (!e.target['product-name'].value || parseFloat(e.target['product-price'].value) <= 0) {
            showAlert('danger', 'Nama dan Harga harus diisi.');
            return;
        }

        const productData = {
            name: e.target['product-name'].value,
            description: e.target['product-desc'].value,
            price: parseFloat(e.target['product-price'].value),
            stock: parseInt(e.target['product-stock'].value),
        };

        try {
            const response = await fetch(url, {
                method: method,
                headers: { 
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${currentToken}`
                },
                body: JSON.stringify(productData)
            });

            if (!response.ok) throw new Error(`Gagal ${isEdit ? 'memperbarui' : 'membuat'} produk. Cek data Anda.`);
            
            productModal.hide();

            showAlert('success', `Data produk berhasil ${isEdit ? 'diperbarui' : 'dibuat'}!`);
            fetchProducts(); 

        } catch (error) {
            showAlert('danger', error.message);
        }
    });

    // --- CRUD Produk: DELETE ---
    
    async function deleteProduct(e) {
        const id = e.target.dataset.id;
        
        if (!confirm(`//WARNING// Yakin ingin menghapus Product_Hash ${id.substring(0, 8)}...?`)) return;

        try {
            const response = await fetch(`${API_BASE_URL}/api/products/${id}`, {
                method: 'DELETE',
                headers: { 'Authorization': `Bearer ${currentToken}` }
            });

            if (!response.ok) throw new Error('Gagal menghapus produk. Coba lagi.');

            showAlert('success', 'Product_Hash berhasil dihapus.');
            fetchProducts(); 

        } catch (error) {
            showAlert('danger', error.message);
        }
    }

    // Initial check on load
    checkAuth();
});