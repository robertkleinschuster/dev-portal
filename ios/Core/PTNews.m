#import "PTNews.h"

@implementation PTNewsItem

+ (instancetype)itemWithApp:(PTApp *)app newApp:(BOOL)newApp installed:(BOOL)installed {
    PTNewsItem *i = [self new];
    i->_app = app;
    i->_newApp = newApp;
    i->_installed = installed;
    return i;
}

@end

@implementation PTNews

+ (NSArray *)newsIn:(PTCatalog *)catalog known:(NSDictionary *)known {
    if (![known isKindOfClass:[NSDictionary class]]) return @[];
    NSMutableArray *out = [NSMutableArray array];
    for (PTApp *a in catalog.apps) {
        NSString *before = [known[a.current.bundle] isKindOfClass:[NSString class]] ? known[a.current.bundle] : nil;
        if (before && [before isEqualToString:a.current.build]) continue;
        PTInstallState mine = [a stateOn:catalog.device];
        if (mine == PTInstallCurrent) continue;   // this device has it already
        [out addObject:[PTNewsItem itemWithApp:a newApp:before == nil installed:mine == PTInstallBehind]];
    }
    return out;
}

+ (NSDictionary *)knownOf:(PTCatalog *)catalog {
    NSMutableDictionary *k = [NSMutableDictionary dictionary];
    for (PTApp *a in catalog.apps) k[a.current.bundle] = a.current.build;
    return k;
}

@end
