
import 'dart:io';

void main() {
  bool berjalan = true;

  while (berjalan) {
    print('================================');
    print('       KALKULATOR DART');
    print('================================');
    print('Nama : Rifki Kurniawan');
    print('NIM  : D0426304');
    print('================================');
    print('PILIH OPERASI MATEMATIKA');
    print('1. Penjumlahan (+)');
    print('2. Pengurangan (-)');
    print('3. Perkalian (*)');
    print('4. Pembagian (/)');
    print('5. Keluar');
    print('================================');

    stdout.write('Masukkan pilihan (1-5): ');
    String? pilihan = stdin.readLineSync();

    if (pilihan == '5') {
      print('\nTerima kasih telah menggunakan kalkulator!');
      berjalan = false;
      continue;
    }

    if (!['1', '2', '3', '4'].contains(pilihan)) {
      print('\nPilihan tidak valid!\n');
      continue;
    }

    stdout.write('Masukkan angka pertama: ');
    double? angka1 = double.tryParse(
      stdin.readLineSync() ?? ''
    );

    stdout.write('Masukkan angka kedua: ');
    double? angka2 = double.tryParse(
      stdin.readLineSync() ?? ''
    );

    if (angka1 == null || angka2 == null) {
      print('\nInput harus berupa angka!\n');
      continue;
    }

    double hasil = 0;
    String operasi = '';

    switch (pilihan) {
      case '1':
        hasil = angka1 + angka2;
        operasi = '+';
        break;

      case '2':
        hasil = angka1 - angka2;
        operasi = '-';
        break;

      case '3':
        hasil = angka1 * angka2;
        operasi = '*';
        break;

      case '4':
        operasi = '/';

        if (angka2 == 0) {
          print('\nError: Tidak bisa membagi dengan nol!\n');
          continue;
        }

        hasil = angka1 / angka2;
        break;
    }

    print('\n================================');
    print('          HASIL PERHITUNGAN');
    print('================================');
    print('$angka1 $operasi $angka2 = $hasil');
    print('================================\n');

    stdout.write('Hitung kembali? (y/n): ');
    String? ulang = stdin.readLineSync();

    if (ulang?.toLowerCase() != 'y') {
      berjalan = false;
      print('\nTerima kasih, program selesai.');
    }

    print('');
  }
}
