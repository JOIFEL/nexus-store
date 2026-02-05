import { Injectable } from '@angular/core';
import * as CryptoJS from 'crypto-js';

@Injectable({
  providedIn: 'root'
})
export class SecurityService {

  // DEBEN SER IDÉNTICAS AL BACKEND (.env)
  private key = CryptoJS.enc.Utf8.parse('12345678901234567890123456789012'); // 32 chars
  private iv = CryptoJS.enc.Utf8.parse('1234567890123456');  // 16 chars

  constructor() { }

  // Encriptar (Para enviar datos al Backend)
  encrypt(value: string): string {
    const encrypted = CryptoJS.AES.encrypt(CryptoJS.enc.Utf8.parse(value), this.key, {
      keySize: 128 / 8,
      iv: this.iv,
      mode: CryptoJS.mode.CBC,
      padding: CryptoJS.pad.Pkcs7
    });

    return encrypted.toString(); // Retorna Base64
  }

  // Desencriptar (Para leer respuestas del Backend)
  decrypt(value: string): string {
    const decrypted = CryptoJS.AES.decrypt(value, this.key, {
      keySize: 128 / 8,
      iv: this.iv,
      mode: CryptoJS.mode.CBC,
      padding: CryptoJS.pad.Pkcs7
    });

    return decrypted.toString(CryptoJS.enc.Utf8);
  }
}