
import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import api from './api';

interface Shop {
    id: string;
    name: string;
    owner_id: string;
    created_at: string;
}

function ShopList() {
    const [shops, setShops] = useState<Shop[]>([]);
    const navigate = useNavigate();

    useEffect(() => {
        api.get<Shop[]>('/shops')
            .then(res => setShops(res.data || []))
            .catch(err => console.error(err));
    }, []);

    const handleLogout = () => {
        localStorage.removeItem('token');
        navigate('/login');
    }

    return (
        <div className="min-h-screen bg-gray-50">
            <nav className="p-4 bg-white shadow flex justify-between">
                <h1 className="text-xl font-bold">Shops</h1>
                <div>
                    <button
                        onClick={() => navigate('/cart')}
                        className="mr-4 text-blue-500 hover:text-blue-700">
                        My Cart
                    </button>
                    <button onClick={handleLogout} className="text-red-500 hover:text-red-700">Logout</button>
                </div>
            </nav>
            <div className="p-8">
                <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
                    {shops.map(shop => (
                        <div
                            key={shop.id}
                            className="p-6 bg-white rounded shadow hover:shadow-lg cursor-pointer transition"
                            onClick={() => navigate(`/shops/${shop.id}`)}
                        >
                            <h2 className="text-xl font-bold mb-2">{shop.name}</h2>
                            <p className="text-gray-600 text-sm">Owner ID: {shop.owner_id}</p>
                            <p className="text-gray-400 text-xs mt-4">Created: {new Date(shop.created_at).toLocaleDateString()}</p>
                        </div>
                    ))}
                </div>
                {shops.length === 0 && <p className="text-center text-gray-500">No shops available.</p>}
            </div>
        </div>
    );
}

export default ShopList;
