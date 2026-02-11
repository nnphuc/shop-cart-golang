
import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import api from './api';

interface Item {
    id: string;
    name: string;
    description: string;
    price: number;
    stock: number;
}

interface Shop {
    id: string;
    name: string;
}

function ItemList() {
    const { id } = useParams();
    const [items, setItems] = useState<Item[]>([]);
    const [shop, setShop] = useState<Shop | null>(null);
    const navigate = useNavigate();

    useEffect(() => {
        if (!id) return;
        // Get Shop Details
        api.get<Shop>(`/shops/${id}`).then(res => setShop(res.data)).catch(console.error);
        // Get Items
        api.get<Item[]>(`/items?shop_id=${id}`).then(res => setItems(res.data || [])).catch(console.error);
    }, [id]);

    const addToCart = async (item: Item) => {
        const cartID = localStorage.getItem('cart_id');

        // If no cart, create one
        let currentCartID = cartID;
        if (!currentCartID) {
            try {
                const res = await api.post('/carts');
                currentCartID = res.data.id;
                if (currentCartID) localStorage.setItem('cart_id', currentCartID);
            } catch (e) {
                alert('Failed to create cart');
                return;
            }
        }

        try {
            await api.post(`/carts/${currentCartID}/items`, {
                id: item.id,
                quantity: 1
            });
            alert('Added to cart!');
        } catch (err) {
            alert('Failed to add item');
        }
    };

    return (
        <div className="min-h-screen bg-gray-50 p-8">
            <button onClick={() => navigate('/')} className="mb-4 text-blue-500 hover:underline">&larr; Back to Shops</button>
            {shop && <h1 className="text-3xl font-bold mb-6">{shop.name} - Items</h1>}

            <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-4">
                {items.map(item => (
                    <div key={item.id} className="p-4 bg-white rounded shadow">
                        <h3 className="text-lg font-bold">{item.name}</h3>
                        <p className="text-gray-600 mb-2">{item.description}</p>
                        <p className="text-blue-600 font-bold mb-4">${item.price}</p>
                        <p className="text-xs text-gray-400 mb-4">Stock: {item.stock}</p>
                        <button
                            onClick={() => addToCart(item)}
                            className="w-full bg-blue-500 text-white py-2 rounded hover:bg-blue-600"
                        >
                            Add to Cart
                        </button>
                    </div>
                ))}
            </div>
            {items.length === 0 && <p>No items found in this shop.</p>}
        </div>
    );
}

export default ItemList;
