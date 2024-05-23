import React, { useState, useEffect } from 'react';
import axios from 'axios';
import logo from './logo.svg';
import './App.css';

function App() {
  const [message, setMessage] = useState('');

  useEffect(() => {
    axios.get('http://localhost:8080/HealthCheck')
      .then(response => {
        setMessage(response.data);
        console.log(response.data)
      })
      .catch(error => {
        console.error("There was an error fetching the data!", error);
      });
  }, []);

  return (
    <div className="App">
      <header className="App-header">
        <img src={logo} className="App-logo" alt="logo" />
        <p>
          Seva Shrihkhala Frontend
        </p>
        <div>
          <h1>{message}</h1>
        </div>
       
      </header>
    </div>
  );
}

export default App;
