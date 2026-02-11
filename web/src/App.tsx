
import React from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import Login from './Login';
import Register from './Register';
import ShopList from './ShopList';
import ItemList from './ItemList';
import Cart from './Cart';

interface PrivateRouteProps {
    children: React.ReactElement;
}

function PrivateRoute({ children }: PrivateRouteProps) {
    const token = localStorage.getItem('token');
    return token ? children : <Navigate to="/login" />;
}

function App() {
    return (
        <Router>
            <Routes>
                <Route path="/login" element={<Login />} />
                <Route path="/register" element={<Register />} />

                <Route path="/" element={
                    <PrivateRoute>
                        <ShopList />
                    </PrivateRoute>
                } />

                <Route path="/shops/:id" element={
                    <PrivateRoute>
                        <ItemList />
                    </PrivateRoute>
                } />

                <Route path="/cart" element={
                    <PrivateRoute>
                        <Cart />
                    </PrivateRoute>
                } />
            </Routes>
        </Router>
    );
}

export default App;
