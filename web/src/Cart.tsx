
import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import api from './api';

interface CartItem {
    id: string;
    quantity: number;
}

interface CartConfig {
    items: CartItem[];
}

function Cart() {
    const [cart, setCart] = useState<CartConfig | null>(null);
    const navigate = useNavigate();
    const cartID = localStorage.getItem('cart_id');

    useEffect(() => {
        if (cartID) {
            api.get<CartConfig>(`/carts/${cartID}`).then(res => {
                setCart(res.data);
            }).catch(console.error);
        }
    }, [cartID]);

    const handleCheckout = async () => {
        try {
            const profile = await api.get('/profile');
            const userID = profile.data.id;

            await api.post('/checkout', {
                cart_id: cartID,
                user_id: userID,
                payment_method: 'credit_card',
                offer_code: ''
            });

            alert('Order Placed Successfully!');
            localStorage.removeItem('cart_id');
            navigate('/');
        } catch (e: any) {
            alert('Checkout Failed: ' + (e.response?.data?.error || e.message));
        }
    };

    if (!cartID) return <div className="p-8">Cart is empty <a href="/">Go Shopping</a></div>;
    if (!cart) return <div className="p-8">Loading...</div>;

    return (
        <div className="min-h-screen bg-gray-50 p-8">
            <button onClick={() => navigate('/')} className="mb-4 text-blue-500 hover:underline">&larr; Back to Shops</button>
            <h1 className="text-2xl font-bold mb-6">Your Cart</h1>

            <div className="bg-white p-6 rounded shadow mb-6">
                {cart.items.map((item, idx) => (
                    <div key={idx} className="flex justify-between border-b py-2">
                        <span>Item ID: {item.id}</span>
                        <span>Qty: {item.quantity}</span>
                    </div>
                ))}
                {cart.items.length === 0 && <p>Cart is empty</p>}
            </div>

            {cart.items.length > 0 && (
                <button
                    onClick={handleCheckout}
                    className="bg-green-500 text-white px-6 py-3 rounded text-lg hover:bg-green-600"
                >
                    Checkout
                </button>
            )}
        </div>
    );
}

export default Cart;
