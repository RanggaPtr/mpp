import { SimpleLayout } from 'src/layouts/simple';

type Props = {
  children: React.ReactNode;
};

export default function MPpLayout({ children }: Props) {
  return (
    <SimpleLayout
      slotProps={{
        header: {
          slotProps: {
            container: { maxWidth: 'xl' },
          },
        },
      }}
    >
      {children}
    </SimpleLayout>
  );
}
